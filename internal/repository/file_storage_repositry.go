package repository

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
	"io"
	"os"

	"github.com/rakot9/ya-practicum-shortener-url-new/internal/config"
	"github.com/rakot9/ya-practicum-shortener-url-new/internal/model"
	"github.com/rakot9/ya-practicum-shortener-url-new/internal/service/task"
)

type FileStorage struct {
	UUID          string `json:"uuid"`
	CorrelationID string `json:"correlation_id"`
	ShortURL      string `json:"short_url"`
	OriginalURL   string `json:"original_url"`
}

// FileStorgeRepository реализует URLRepository для хранения данных в оперативной памяти.
type FileStorgeRepository struct {
	configParams config.Flags
	file         *os.File
}

func NewFileStorgeRepository(configParams config.Flags) (*FileStorgeRepository, error) {

	file, err := os.OpenFile(configParams.FlagFileStoragePath, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0666)
	if err != nil {
		return nil, fmt.Errorf("failed to open storage file: %w", err)
	}

	return &FileStorgeRepository{
		configParams: configParams,
		file:         file,
	}, nil
}

func (r *FileStorgeRepository) Save(ctx context.Context, key string, URL string, correlationID string, userID *int32) (string, error) {
	idV4 := uuid.New()

	saveData := FileStorage{
		UUID:          idV4.String(),
		CorrelationID: correlationID,
		ShortURL:      key,
		OriginalURL:   URL,
	}

	data, err := json.Marshal(saveData)
	if err != nil {
		return "", err
	}

	data = append(data, '\n')

	_, err = r.file.Write(data)

	return key, err
}

func (r *FileStorgeRepository) Find(ctx context.Context, key string) (string, bool, error) {
	if _, err := r.file.Seek(0, io.SeekStart); err != nil {
		return "", false, err
	}

	scanner := bufio.NewScanner(r.file)

	lineNum := 0

	for scanner.Scan() {
		lineNum++

		lineBytes := scanner.Bytes()

		var fileStorage FileStorage

		err := json.Unmarshal(lineBytes, &fileStorage)

		if err != nil {
			continue
		}

		if fileStorage.ShortURL == key {
			return fileStorage.OriginalURL, false, nil
		}

	}

	if err := scanner.Err(); err != nil {
		return "", false, err
	}

	return "", false, fmt.Errorf("key not found in storage file %s: %w", key, ErrNotFound)
}

func (r *FileStorgeRepository) FindByOriginalURL(ctx context.Context, URL string) (string, error) {
	if _, err := r.file.Seek(0, io.SeekStart); err != nil {
		return "", err
	}

	scanner := bufio.NewScanner(r.file)

	lineNum := 0

	for scanner.Scan() {
		lineNum++

		lineBytes := scanner.Bytes()

		var fileStorage FileStorage

		err := json.Unmarshal(lineBytes, &fileStorage)

		if err != nil {
			continue
		}

		if fileStorage.OriginalURL == URL {
			return fileStorage.ShortURL, nil
		}

	}

	if err := scanner.Err(); err != nil {
		return "", err
	}

	return "", fmt.Errorf("key not found in storage file %w", ErrNotFound)
}

func (r *FileStorgeRepository) Close() error {
	if r.file != nil {
		return r.file.Close()
	}
	return nil
}

func (r *FileStorgeRepository) GetLastUserID() (int, error) {
	return 1, nil
}

func (r *FileStorgeRepository) FindUserURLs(ctx context.Context, userID *int32) ([]model.Shortener, error) {
	return nil, nil
}

func (r *FileStorgeRepository) DeleteUserURLs(ctx context.Context, tasks []task.DeleteTask) error {
	return nil
}
