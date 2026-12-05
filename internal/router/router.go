package router

import (
	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/rakot9/ya-practicum-shortener-url-new/internal/config"
	"github.com/rakot9/ya-practicum-shortener-url-new/internal/handler"
	shortenerMiddleware "github.com/rakot9/ya-practicum-shortener-url-new/internal/middleware"
	"go.uber.org/zap"
)

func Router(h *handler.Handler, zapLogger *zap.Logger, config config.Flags) chi.Router {
	r := chi.NewRouter()

	r.Use(chiMiddleware.StripSlashes)

	// attach middleware
	r.Use(shortenerMiddleware.EnsureUserCookieMiddleware(zapLogger, config.CookieSecret))
	r.Use(shortenerMiddleware.ZapLogger(zapLogger))
	r.Use(shortenerMiddleware.GzipMiddleware)

	// call handlers
	r.Post("/api/shorten", h.APIShortURL)
	r.Post("/api/shorten/batch", h.APIShortURLBatch)
	r.Get("/api/user/urls", h.APIUserURLs)
	r.Delete("/api/user/urls", h.APIUserURLsDelete)

	r.Get("/{id}", h.PageByID)
	r.Get("/ping", h.PingDB)
	r.Post("/", h.MainPage)

	return r
}
