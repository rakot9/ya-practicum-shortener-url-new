package handler

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/rakot9/ya-practicum-shortener-url-new/internal/config"
	"github.com/rakot9/ya-practicum-shortener-url-new/internal/config/db"
	"github.com/rakot9/ya-practicum-shortener-url-new/internal/repository"
	"github.com/rakot9/ya-practicum-shortener-url-new/internal/service"
	"github.com/rakot9/ya-practicum-shortener-url-new/internal/service/txctx"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

type mockRepo struct {
	storage map[string]string
}

func (m *mockRepo) Save(key, value string) (string, error) {
	m.storage[key] = value
	return key, nil
}

func (m *mockRepo) Find(key string) (string, error) {
	val, ok := m.storage[key]
	if !ok {
		return "", repository.ErrNotFound
	}
	return val, nil
}

func initRepository(configParams config.Flags) service.URLRepository {
	return repository.NewInMemoryRepository(configParams)
}

// Инициализация хендлера с mock сервисом
func setupTestHandler(configParams config.Flags, storageRepo service.URLRepository, txm *txctx.TxManager, logger *zap.Logger) *Handler {
	var userContext service.UserContext
	// userRepo := repository.NewUserRepository(txm.GetPool())
	// userContext := service.NewUserService(userRepo)

	zapLogger, _ := zap.NewProduction()
	defer zapLogger.Sync()

	service := service.NewURLService(storageRepo, txm, userContext, zapLogger)

	cfg := &FlagEnv{
		FlagRunAddr:           configParams.FlagRunAddr,
		FlagRunShorternerAddr: configParams.FlagRunShorternerAddr,
	}

	return NewHandler(service, cfg, txm, logger)
}

func TestHandler_MainPage(t *testing.T) {
	flags := config.Flags{
		FlagRunAddr:           "localhost:8080",
		FlagRunShorternerAddr: "http://localhost:8080",
		FlagFileStoragePath:   "",
		FlagInMemoryStorage:   true,
		FlagDBDSN:             "",
	}

	zapLogger, _ := zap.NewProduction()
	defer zapLogger.Sync()

	ctx := context.Background()
	txm := db.Parse(ctx, flags.FlagDBDSN, zapLogger)

	repo := initRepository(flags)
	h := setupTestHandler(flags, repo, txm, zapLogger)

	tests := []struct {
		name         string
		contentType  string
		body         string
		wantStatus   int
		wantBodyPart string
	}{
		{
			name:         "Успешное сокращение URL",
			contentType:  "text/plain",
			body:         "https://yandex.ru",
			wantStatus:   http.StatusCreated,
			wantBodyPart: "http://localhost:8080/",
		},
		{
			name:         "Неверный Content-Type",
			contentType:  "application/json",
			body:         "https://yandex.ru",
			wantStatus:   http.StatusBadRequest,
			wantBodyPart: "Неверный http метод запроса",
		},
		{
			name:         "Пустой тип контента",
			contentType:  "",
			body:         "https://yandex.ru",
			wantStatus:   http.StatusBadRequest,
			wantBodyPart: "Неверный http метод запроса",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			if tt.contentType != "" {
				request.Header.Set("Content-Type", tt.contentType)
			}

			recorder := httptest.NewRecorder()
			h.MainPage(recorder, request)

			res := recorder.Result()
			defer res.Body.Close()

			resBody, err := io.ReadAll(res.Body)
			assert.NoError(t, err)

			assert.Equal(t, tt.wantStatus, res.StatusCode)
			assert.Contains(t, string(resBody), tt.wantBodyPart)

			if tt.wantStatus == http.StatusCreated {
				assert.Equal(t, "text/plain", res.Header.Get("Content-Type"))
			}
		})
	}
}

func TestHandler_PageByID(t *testing.T) {
	flags := config.Flags{
		FlagRunAddr:           "localhost:8080",
		FlagRunShorternerAddr: "http://localhost:8080",
		FlagFileStoragePath:   "shortener.txt",
		FlagInMemoryStorage:   true,
	}

	zapLogger, _ := zap.NewProduction()
	defer zapLogger.Sync()

	ctx := context.Background()
	txm := db.Parse(ctx, flags.FlagDBDSN, zapLogger)

	repo := initRepository(flags)
	h := setupTestHandler(flags, repo, txm, zapLogger)

	var userID int32 = 1

	// Предзаполняем репозиторий для теста существующего ID
	targetURL := "https://yandex.ru"
	existingID := "shortKey123"
	existingID, _ = repo.Save(ctx, existingID, targetURL, "", &userID)

	tests := []struct {
		name       string
		urlID      string
		wantStatus int
		wantLoc    string
	}{
		{
			name:       "Редирект по существующему ID",
			urlID:      existingID,
			wantStatus: http.StatusTemporaryRedirect,
			wantLoc:    targetURL,
		},
		{
			name:       "ID не найден в базе",
			urlID:      "nonexistentID",
			wantStatus: http.StatusBadRequest,
			wantLoc:    "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := chi.NewRouter()
			r.Get("/{id}", h.PageByID)

			request := httptest.NewRequest(http.MethodGet, "/"+tt.urlID, nil)
			recorder := httptest.NewRecorder()

			r.ServeHTTP(recorder, request)

			res := recorder.Result()
			defer res.Body.Close()

			assert.Equal(t, tt.wantStatus, res.StatusCode)
			if tt.wantLoc != "" {
				assert.Equal(t, tt.wantLoc, res.Header.Get("Location"))
			}
		})
	}
}
