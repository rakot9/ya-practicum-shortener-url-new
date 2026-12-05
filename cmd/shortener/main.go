package main

import (
	"context"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/rakot9/ya-practicum-shortener-url-new/internal/config"
	"github.com/rakot9/ya-practicum-shortener-url-new/internal/config/db"
	"github.com/rakot9/ya-practicum-shortener-url-new/internal/handler"
	"github.com/rakot9/ya-practicum-shortener-url-new/internal/repository"
	"github.com/rakot9/ya-practicum-shortener-url-new/internal/router"
	"github.com/rakot9/ya-practicum-shortener-url-new/internal/service"
	"github.com/rakot9/ya-practicum-shortener-url-new/internal/service/txctx"
	"github.com/rakot9/ya-practicum-shortener-url-new/migrations"
	"go.uber.org/zap"
)

type application struct {
	logger       *zap.Logger
	configParams config.Flags
	txm          *txctx.TxManager
}

func main() {
	// configure logger
	zapLogger, _ := zap.NewProduction()
	defer zapLogger.Sync()

	// get configuration to run app
	flags, err := config.ParseFlags(os.Args[1:])

	if err != nil {
		zapLogger.Error("Ошибка при загрузке конфигурации: ", zap.Error(err))
		os.Exit(1)
	}

	// configure DB connecton
	ctx := context.Background()
	txm := db.Parse(ctx, flags.FlagDBDSN, zapLogger)

	app := &application{
		logger:       zapLogger,
		configParams: flags,
		txm:          txm,
	}

	// init storage repository
	storageRepo := app.initRepository()

	// configure handler
	handler := app.configureHandler(storageRepo)

	// call router
	router := router.Router(handler, zapLogger, flags)

	// close openned file handler
	defer func() {
		if err := storageRepo.Close(); err != nil {
			app.logger.Error("Ошибка при закрытии файла хранилища: ", zap.Error(err))
		}
	}()

	if err := app.run(router); err != nil {
		app.logger.Error("Ошибка при загрузке конфигурации: ", zap.Error(err))
		os.Exit(1)
	}
}

func (app *application) configureHandler(storageRepo service.URLRepository) *handler.Handler {

	var userContext service.UserContext
	// Инициализируем функционал получения пользователя из контекста
	if app.configParams.FlagDBDSN != "" {
		userRepo := repository.NewUserRepository(app.txm.GetPool())
		userContext = service.NewUserService(userRepo)
	}

	service := service.NewURLService(storageRepo, app.txm, userContext, app.logger)

	cfg := &handler.FlagEnv{
		FlagRunAddr:           app.configParams.FlagRunAddr,
		FlagRunShorternerAddr: app.configParams.FlagRunShorternerAddr,
		FlagDBDSN:             app.configParams.FlagDBDSN,
	}

	return handler.NewHandler(service, cfg, app.txm, app.logger)
}

func (app *application) initRepository() service.URLRepository {
	var repo service.URLRepository
	var err error

	// DB storage
	if app.configParams.FlagDBDSN != "" {
		// DB repo
		repo, err = repository.NewDBStorgeRepository(app.txm.GetPool())

		if err != nil {
			app.logger.Error("Ошибка при инициализации репозитория DB: ", zap.Error(err))
			os.Exit(1)
		}

		if err := migrations.Run(app.configParams.FlagDBDSN); err != nil {
			app.logger.Error("Не удалось применить миграции", zap.Error(err))
		}

		app.logger.Info("Миграции актуальны, запускаем приложение...")
	} else {
		if app.configParams.FlagFileStoragePath != "" {
			repo, err = repository.NewFileStorgeRepository(app.configParams)

			if err != nil {
				app.logger.Error("Ошибка при инициализации репозитория хранилищац файлов: ", zap.Error(err))
				os.Exit(1)
			}
		} else {
			repo = repository.NewInMemoryRepository(app.configParams)
		}
	}

	return repo
}

func (app *application) run(router chi.Router) error {
	return http.ListenAndServe(app.configParams.FlagRunAddr, router)
}
