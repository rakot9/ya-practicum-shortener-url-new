package service

import (
	"context"
	"errors"
	"github.com/rakot9/ya-practicum-shortener-url-new/internal/config"
	"github.com/rakot9/ya-practicum-shortener-url-new/internal/config/db"
	"github.com/rakot9/ya-practicum-shortener-url-new/internal/model"
	"github.com/rakot9/ya-practicum-shortener-url-new/internal/repository"
	"github.com/rakot9/ya-practicum-shortener-url-new/internal/service/task"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"
	"testing"
)

type MockURLRepository struct {
	mock.Mock
}

func (m *MockURLRepository) Find(ctx context.Context, key string) (string, bool, error) {
	args := m.Called(key)
	return args.String(0), false, args.Error(1)
}

func (m *MockURLRepository) Save(ctx context.Context, key string, url string, correlationID string, userID *int32) (string, error) {
	args := m.Called(key, url)
	return key, args.Error(0)
}

func (m *MockURLRepository) FindByOriginalURL(ctx context.Context, URL string) (string, error) {
	return "", nil
}

func (m *MockURLRepository) Close() error {
	return nil
}

func (m *MockURLRepository) GetLastUserId() (int, error) {
	return 1, nil
}

func (r *MockURLRepository) FindUser(ctx context.Context, userID *int32) (*model.User, error) {
	return nil, nil
}

func (r *MockURLRepository) FindOrCreateUser(ctx context.Context, uuid string, email string, password string) (*int, error) {

	return nil, nil
}

func (r *MockURLRepository) FindUserURLs(ctx context.Context, userID *int32) ([]model.Shortener, error) {
	return nil, nil
}

func (r *MockURLRepository) DeleteUserURLs(ctx context.Context, tasks []task.DeleteTask) error {
	return nil
}

func TestURLService_ShortenURL_Success(t *testing.T) {

	flags := config.Flags{
		FlagDBDSN: "postgres://test:test@127.0.0.1:5432/test?sslmode=disable",
	}

	zapLogger, _ := zap.NewProduction()
	defer zapLogger.Sync()

	ctx := context.Background()
	txm := db.Parse(ctx, flags.FlagDBDSN, zapLogger)
	mockRepo := new(MockURLRepository)

	userRepo := repository.NewUserRepository(txm.GetPool())
	userContext := NewUserService(userRepo)

	service := NewURLService(mockRepo, txm, userContext, zapLogger)

	targetURL := "https://yandex.ru"

	// Настраиваем мок:
	// 1. Метод Find вернет ErrNotFound, значит ключ свободен.
	// 2. Метод Save успешно сохранит пару ключ-значение.
	mockRepo.On("Find", mock.AnythingOfType("string")).Return("", repository.ErrNotFound).Once()
	mockRepo.On("Save", mock.AnythingOfType("string"), targetURL).Return(nil).Once()

	key, err := service.ShortenURL(ctx, targetURL, "")

	assert.NoError(t, err)
	assert.NotEmpty(t, key)
	// Ключ должен быть длиной от 6 до 9 символов (исходя из логики generateKey)
	assert.GreaterOrEqual(t, len(key), 6)
	assert.LessOrEqual(t, len(key), 9)
	mockRepo.AssertExpectations(t)
}

func TestURLService_ShortenURL_CollisionResolved(t *testing.T) {
	flags := config.Flags{
		FlagDBDSN: "postgres://test:test@127.0.0.1:5432/test?sslmode=disable",
	}

	zapLogger, _ := zap.NewProduction()
	defer zapLogger.Sync()

	ctx := context.Background()
	txm := db.Parse(ctx, flags.FlagDBDSN, zapLogger)
	mockRepo := new(MockURLRepository)

	userRepo := repository.NewUserRepository(txm.GetPool())
	userContext := NewUserService(userRepo)

	service := NewURLService(mockRepo, txm, userContext, zapLogger)

	targetURL := "https://yandex.ru"

	// Симулируем коллизию:
	// 1-я попытка: ключ найден в БД (коллизия)
	mockRepo.On("Find", mock.AnythingOfType("string")).Return("https://old-url.com", nil).Once()

	// 2-я попытка: новый сгенерированный ключ свободен
	mockRepo.On("Find", mock.AnythingOfType("string")).Return("", repository.ErrNotFound).Once()
	mockRepo.On("Save", mock.AnythingOfType("string"), targetURL).Return(nil).Once()

	key, err := service.ShortenURL(ctx, targetURL, "")

	assert.NoError(t, err)
	assert.NotEmpty(t, key)
	mockRepo.AssertExpectations(t)
}

func TestURLService_ShortenURL_AttemptsExceeded(t *testing.T) {
	flags := config.Flags{
		FlagDBDSN: "postgres://test:test@127.0.0.1:5432/test?sslmode=disable",
	}

	zapLogger, _ := zap.NewProduction()
	defer zapLogger.Sync()

	ctx := context.Background()
	txm := db.Parse(ctx, flags.FlagDBDSN, zapLogger)
	mockRepo := new(MockURLRepository)

	userRepo := repository.NewUserRepository(txm.GetPool())
	userContext := NewUserService(userRepo)

	service := NewURLService(mockRepo, txm, userContext, zapLogger)

	targetURL := "https://yandex.ru"

	// Симулируем жесткую коллизию: все 10 раз Find возвращает существующий URL
	mockRepo.On("Find", mock.AnythingOfType("string")).Return("https://existing.com", nil).Times(10)

	key, err := service.ShortenURL(ctx, targetURL, "")

	assert.Empty(t, key)
	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrCountAttemptExceed)
	mockRepo.AssertExpectations(t)
}

func TestURLService_ShortenURL_RepoFindError(t *testing.T) {
	flags := config.Flags{
		FlagDBDSN: "postgres://test:test@127.0.0.1:5432/test?sslmode=disable",
	}

	zapLogger, _ := zap.NewProduction()
	defer zapLogger.Sync()

	ctx := context.Background()
	txm := db.Parse(ctx, flags.FlagDBDSN, zapLogger)
	mockRepo := new(MockURLRepository)

	userRepo := repository.NewUserRepository(txm.GetPool())
	userContext := NewUserService(userRepo)

	service := NewURLService(mockRepo, txm, userContext, zapLogger)

	targetURL := "https://yandex.ru"
	dbErr := errors.New("connection timeout")

	// Симулируем критическую ошибку БД при поиске ключа
	mockRepo.On("Find", mock.AnythingOfType("string")).Return("", dbErr).Once()

	key, err := service.ShortenURL(ctx, targetURL, "")

	assert.Empty(t, key)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to check key existence")
	mockRepo.AssertExpectations(t)
}

func TestURLService_ShortenURL_RepoSaveError(t *testing.T) {
	flags := config.Flags{
		FlagDBDSN: "postgres://test:test@127.0.0.1:5432/test?sslmode=disable",
	}

	zapLogger, _ := zap.NewProduction()
	defer zapLogger.Sync()

	ctx := context.Background()
	txm := db.Parse(ctx, flags.FlagDBDSN, zapLogger)
	mockRepo := new(MockURLRepository)

	userRepo := repository.NewUserRepository(txm.GetPool())
	userContext := NewUserService(userRepo)

	service := NewURLService(mockRepo, txm, userContext, zapLogger)

	targetURL := "https://yandex.ru"
	dbErr := errors.New("write permission denied")

	// Ключ свободен, но при сохранении падает ошибка
	mockRepo.On("Find", mock.AnythingOfType("string")).Return("", repository.ErrNotFound).Once()
	mockRepo.On("Save", mock.AnythingOfType("string"), targetURL).Return(dbErr).Once()

	key, err := service.ShortenURL(ctx, targetURL, "")

	assert.Empty(t, key)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to save url")
	mockRepo.AssertExpectations(t)
}

func TestURLService_GetURL_Success(t *testing.T) {
	flags := config.Flags{
		FlagDBDSN: "postgres://test:test@127.0.0.1:5432/test?sslmode=disable",
	}

	zapLogger, _ := zap.NewProduction()
	defer zapLogger.Sync()

	ctx := context.Background()
	txm := db.Parse(ctx, flags.FlagDBDSN, zapLogger)
	mockRepo := new(MockURLRepository)

	userRepo := repository.NewUserRepository(txm.GetPool())
	userContext := NewUserService(userRepo)

	service := NewURLService(mockRepo, txm, userContext, zapLogger)

	expectedKey := "aB3dE6"
	expectedURL := "https://yandex.ru"

	mockRepo.On("Find", expectedKey).Return(expectedURL, nil).Once()

	url, _, err := service.GetURL(ctx, expectedKey)

	assert.NoError(t, err)
	assert.Equal(t, expectedURL, url)
	mockRepo.AssertExpectations(t)
}

func TestURLService_GetURL_NotFound(t *testing.T) {
	flags := config.Flags{
		FlagDBDSN: "postgres://test:test@127.0.0.1:5432/test?sslmode=disable",
	}

	zapLogger, _ := zap.NewProduction()
	defer zapLogger.Sync()

	ctx := context.Background()
	txm := db.Parse(ctx, flags.FlagDBDSN, zapLogger)
	mockRepo := new(MockURLRepository)

	userRepo := repository.NewUserRepository(txm.GetPool())
	userContext := NewUserService(userRepo)

	service := NewURLService(mockRepo, txm, userContext, zapLogger)

	expectedKey := "nonexistent"

	mockRepo.On("Find", expectedKey).Return("", repository.ErrNotFound).Once()

	url, _, err := service.GetURL(ctx, expectedKey)

	assert.Empty(t, url)
	assert.Error(t, err)
	assert.ErrorIs(t, err, repository.ErrNotFound)
	mockRepo.AssertExpectations(t)
}
