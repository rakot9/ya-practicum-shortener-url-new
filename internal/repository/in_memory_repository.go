package repository

import (
	"context"
	"errors"
	"fmt"
	"github.com/rakot9/ya-practicum-shortener-url-new/internal/config"
	"github.com/rakot9/ya-practicum-shortener-url-new/internal/model"
	"github.com/rakot9/ya-practicum-shortener-url-new/internal/service/task"
	"sync"
)

var ErrNotFound = errors.New("resource not found")

// InMemoryRepository реализует URLRepository для хранения данных в оперативной памяти.
type InMemoryRepository struct {
	mu           sync.RWMutex
	store        map[string]string
	configParams config.Flags
}

func NewInMemoryRepository(configParams config.Flags) *InMemoryRepository {
	return &InMemoryRepository{
		store:        make(map[string]string),
		configParams: configParams,
	}
}

func (r *InMemoryRepository) Save(ctx context.Context, key string, url string, correlationID string, userID *int32) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.store[key] = url
	return key, nil
}

func (r *InMemoryRepository) Find(ctx context.Context, key string) (string, bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	url, exists := r.store[key]
	if !exists {
		return "", false, fmt.Errorf("key not found %s: %w", key, ErrNotFound)
	}
	return url, false, nil
}

func (r *InMemoryRepository) FindByOriginalURL(ctx context.Context, URL string) (string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for keyStore, valueStore := range r.store {
		if valueStore == URL {
			return keyStore, nil
		}
	}

	return "", nil
}

func (r *InMemoryRepository) Close() error {
	return nil
}

func (r *InMemoryRepository) GetLastUserID() (int, error) {
	return 1, nil
}

func (r *InMemoryRepository) FindUserURLs(ctx context.Context, userID *int32) ([]model.Shortener, error) {
	return nil, nil
}

func (r *InMemoryRepository) DeleteUserURLs(ctx context.Context, tasks []task.DeleteTask) error {
	return nil
}
