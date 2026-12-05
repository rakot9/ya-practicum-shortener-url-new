package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"net/url"
	"sync"
	"time"

	"github.com/rakot9/ya-practicum-shortener-url-new/internal/model"
	"github.com/rakot9/ya-practicum-shortener-url-new/internal/repository"
	"github.com/rakot9/ya-practicum-shortener-url-new/internal/service/task"
	"github.com/rakot9/ya-practicum-shortener-url-new/internal/service/txctx"
	"go.uber.org/zap"
)

const base62Alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

var ErrCountAttemptExceed = errors.New("count attempt exceed")
var ErrOriginalURLAlreadyExist = errors.New("original URL already processed")
var ErrInternalServerError = errors.New("internal server error")
var ErrServerError = errors.New("server error")
var ErrBadRequest = errors.New("bad request")

type BatchError struct {
	IsOrigURLInStorage bool
	Err                error
}

type URLRepository interface {
	Save(ctx context.Context, key string, url string, correlationID string, userID *int32) (string, error)
	Find(ctx context.Context, key string) (string, bool, error)
	FindByOriginalURL(ctx context.Context, URL string) (string, error)
	Close() error
	FindUserURLs(ctx context.Context, userID *int32) ([]model.Shortener, error)
	DeleteUserURLs(ctx context.Context, tasks []task.DeleteTask) error
}

type UserContext interface {
	getUser(ctx context.Context) (*int32, error)
}

// URLService управляет бизнес-логикой генерации ключей и координирует работу с репозиторием.
type URLService struct {
	storageRepo URLRepository
	Txm         *txctx.TxManager
	userContext UserContext
	deleteChan  chan task.DeleteTask
	wg          sync.WaitGroup
	logger      *zap.Logger
}

// NewURLService принимает любой репозиторий, удовлетворяющий интерфейсу URLRepository.
func NewURLService(storageRepo URLRepository, txm *txctx.TxManager, userContext UserContext, logger *zap.Logger) *URLService {
	s := &URLService{
		storageRepo: storageRepo,
		Txm:         txm,
		userContext: userContext,
		logger:      logger,
		deleteChan:  make(chan task.DeleteTask, 1024),
	}

	s.wg.Add(1)
	go s.flushWorker()

	return s
}

// ShortenURL генерирует уникальный ключ и сохраняет его в репозиторий.
func (s *URLService) ShortenURL(ctx context.Context, url string, correlationID string) (string, error) {
	for i := 10; i > 0; i-- {

		shortURL, err := s.storageRepo.FindByOriginalURL(ctx, url)

		if err != nil {
			if !errors.Is(err, repository.ErrNotFound) {
				return "", fmt.Errorf("%w", err)
			}
		}

		if shortURL != "" {
			return shortURL, fmt.Errorf("%w", ErrOriginalURLAlreadyExist)
		}

		key, err := s.generateKey()
		if err != nil {
			return "", fmt.Errorf("failed to generate random id: %w", err)
		}

		// Проверяем, существует ли уже ключ в репозитории
		_, _, err = s.storageRepo.Find(ctx, key)
		if errors.Is(err, repository.ErrNotFound) {
			// Ключ свободен, сохраняем и выходим из цикла

			var userID *int32

			userID, err := s.getUser(ctx)
			if err != nil {
				return "", fmt.Errorf("failed use user for the store: %w", err)
			}

			if key, err = s.storageRepo.Save(ctx, key, url, correlationID, userID); err != nil {
				fmt.Printf("Save error %v", err)
				return "", fmt.Errorf("failed to save url: %w", err)
			}
			return key, nil
		}
		if err != nil {
			// Если произошла другая ошибка (например, упала БД), возвращаем её
			return "", fmt.Errorf("failed to check key existence: %w", err)
		}
	}

	return "", fmt.Errorf("failed generate key 10 attempt exceed for url %s error %w", url, ErrCountAttemptExceed)
}

func (s *URLService) ShortenBatch(ctx context.Context, batchRequestItems []model.BatchRequestItem, domain string) ([]model.BatchResponseItem, error) {

	var BatchURLsItems []model.BatchResponseItem

	isSetOriginalURLInStorage := false

	err := s.Txm.RunInTx(ctx, s.logger, func(ctx context.Context) error {

		var err error

		for _, item := range batchRequestItems {
			var key string

			key, err = s.ShortenURL(ctx, item.OriginalURL, item.CorrelationID)

			if err != nil {
				if errors.Is(err, ErrOriginalURLAlreadyExist) {
					isSetOriginalURLInStorage = true
				}
				if errors.Is(err, ErrCountAttemptExceed) {
					s.logger.Error("count attempt (10) exceed for generate key. URL", zap.Error(err))
					return fmt.Errorf("count attempt (10) exceed for generate key. URL: %w", ErrServerError)
				}
				if !isSetOriginalURLInStorage {
					return fmt.Errorf("internal error: %w", ErrInternalServerError)
				}
			}

			url, err := url.JoinPath(domain, key)

			if err != nil {
				return fmt.Errorf("join short url: %w", ErrBadRequest)
			}

			var responseItems = model.BatchResponseItem{
				CorrelationID: item.CorrelationID,
				ShortURL:      url,
			}

			BatchURLsItems = append(BatchURLsItems, responseItems)
		}

		return err
	})

	if err != nil {
		err = &BatchError{
			IsOrigURLInStorage: isSetOriginalURLInStorage,
			Err:                err,
		}
	}

	return BatchURLsItems, err
}

// GetURL возвращает оригинальный URL по его короткому ключу.
func (s *URLService) GetURL(ctx context.Context, key string) (string, bool, error) {
	return s.storageRepo.Find(ctx, key)
}

func (s *URLService) GetUserURLs(ctx context.Context, domain string) ([]model.BatchResponseUserURLItem, error) {
	var userID *int32

	userID, err := s.getUser(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed use user for the store: %w", err)
	}

	userURLs, err := s.storageRepo.FindUserURLs(ctx, userID)

	if err != nil {
		return nil, err
	}

	var batchUserURLs []model.BatchResponseUserURLItem

	for _, userURLValue := range userURLs {

		url, err := url.JoinPath(domain, userURLValue.ShortURL)

		if err != nil {
			return nil, fmt.Errorf("join short url: %w", ErrBadRequest)
		}

		userURLItem := model.BatchResponseUserURLItem{
			OriginalURL: userURLValue.OriginalURL,
			ShortURL:    url,
		}

		batchUserURLs = append(batchUserURLs, userURLItem)
	}

	return batchUserURLs, nil
}

func (s *URLService) DeleteUserURLs(ctx context.Context, URLs []string) error {
	var userID *int32

	userID, err := s.getUser(ctx)
	if err != nil || userID == nil {
		return fmt.Errorf("failed use user for the store: %w", err)
	}

	for _, url := range URLs {
		task := task.DeleteTask{
			ShortURL: url,
			UserID:   userID,
		}

		select {
		case s.deleteChan <- task:
			// Успешно передали в фоновую обработку
		case <-ctx.Done():
			// Если канал переполнен и клиент отменил запрос / вышел таймаут
			return ctx.Err()
		}
	}
	return nil
}

func (s *URLService) getUser(ctx context.Context) (*int32, error) {
	if s.userContext == nil {
		return nil, nil
	}

	userID, err := s.userContext.getUser(ctx)
	if err != nil || userID == nil {
		return nil, fmt.Errorf("failed use user for the store: %w", err)
	}

	return userID, nil
}

// flushWorker работает в фоне, накапливает задачи и пачкой отправляет их в БД.
func (s *URLService) flushWorker() {
	defer s.wg.Done()

	ticker := time.NewTicker(2 * time.Second) // Сбрасываем в БД раз в 2 секунды
	defer ticker.Stop()

	var batch []task.DeleteTask
	const maxBatchSize = 100

	flush := func() {
		if len(batch) == 0 {
			return
		}

		// Создаём независимый от HTTP-запроса контекст с таймаутом на запрос к БД
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := s.storageRepo.DeleteUserURLs(ctx, batch); err != nil {
			// Ошибку БД только логируем, клиенту 500 уже не отдаём
			s.logger.Error("failed to batch delete URLs in background", zap.Error(err))
		}

		// Очищаем слайс, сохраняя выделенную память (capacity)
		batch = batch[:0]
	}

	for {
		select {
		case task, ok := <-s.deleteChan:
			if !ok {
				// Канал закрыт (идёт остановка сервера) — дописываем остатки и выходим
				flush()
				return
			}
			batch = append(batch, task)
			if len(batch) >= maxBatchSize {
				flush()
			}

		case <-ticker.C:
			flush()
		}
	}
}

func (s *URLService) Close() {
	close(s.deleteChan)
	s.wg.Wait()
}

// Вспомогательный метод генерации ключа остался внутри сервиса, так как это бизнес-логика.
func (s *URLService) generateKey() (string, error) {
	lengthBig, err := rand.Int(rand.Reader, big.NewInt(4)) // случайное число от 0 до 3
	if err != nil {
		return "", err
	}
	length := int(lengthBig.Int64()) + 6

	b := make([]byte, length)
	alphabetLen := big.NewInt(int64(len(base62Alphabet)))

	for i := 0; i < length; i++ {
		idx, err := rand.Int(rand.Reader, alphabetLen)
		if err != nil {
			return "", err
		}
		b[i] = base62Alphabet[idx.Int64()]
	}

	return string(b), nil
}

func (e *BatchError) Error() string {
	if e == nil {
		return "<nil>"
	}

	return fmt.Sprintf("batch error: %v", e.Err)
}

func (e *BatchError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}
