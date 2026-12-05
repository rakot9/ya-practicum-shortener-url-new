package router

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/rakot9/ya-practicum-shortener-url-new/internal/config"
	"github.com/rakot9/ya-practicum-shortener-url-new/internal/config/db"
	"github.com/rakot9/ya-practicum-shortener-url-new/internal/handler"
	"github.com/rakot9/ya-practicum-shortener-url-new/internal/repository"
	"github.com/rakot9/ya-practicum-shortener-url-new/internal/service"
	"github.com/rakot9/ya-practicum-shortener-url-new/internal/service/txctx"
	"go.uber.org/zap"
)

func initRepository(configParams config.Flags) service.URLRepository {
	return repository.NewInMemoryRepository(configParams)
}

// Инициализация хендлера с mock сервисом
func setupTestHandler(configParams config.Flags, storageRepo service.URLRepository, txm *txctx.TxManager, logger *zap.Logger) *handler.Handler {
	// userRepo := repository.NewUserRepository(txm.GetPool())
	// userContext := service.NewUserService(userRepo)
	var userContext service.UserContext

	zapLogger, _ := zap.NewProduction()
	defer zapLogger.Sync()

	service := service.NewURLService(storageRepo, txm, userContext, zapLogger)

	cfg := &handler.FlagEnv{
		FlagRunAddr:           configParams.FlagRunAddr,
		FlagRunShorternerAddr: configParams.FlagRunShorternerAddr,
	}

	return handler.NewHandler(service, cfg, txm, logger)
}

func TestRouter(t *testing.T) {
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

	r := Router(h, zapLogger, flags)

	// Структура табличного теста
	tests := []struct {
		name           string
		method         string
		url            string
		body           string
		expectedStatus int
	}{
		{
			name:           "POST - create short URL",
			method:         http.MethodPost,
			url:            "/",
			body:           "https://yandex.ru",
			expectedStatus: http.StatusCreated,
		},
		{
			name:           "GET - root URL with wrong method",
			method:         http.MethodGet,
			url:            "/",
			body:           "",
			expectedStatus: http.StatusMethodNotAllowed,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// 1. Создаем виртуальный HTTP-запрос
			req, err := http.NewRequest(tc.method, tc.url, strings.NewReader(tc.body))
			if err != nil {
				t.Fatalf("failed to create request: %v", err)
			}

			req.Header.Set("Content-Type", "text/plain")

			// 2. Создаем инструмент для записи ответа
			rec := httptest.NewRecorder()

			// 3. Отправляем запрос напрямую в тестируемый роутер
			r.ServeHTTP(rec, req)

			// 4. Проверяем соответствие статус-кода ответа
			if rec.Code != tc.expectedStatus {
				t.Errorf("case '%s' failed: expected status %d, got %d", tc.name, tc.expectedStatus, rec.Code)
			}
		})
	}
}
