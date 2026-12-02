package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"

	"net/http"
	"net/url"
	"strings"

	"github.com/rakot9/ya-practicum-shortener-url-new/internal/model"
	"github.com/rakot9/ya-practicum-shortener-url-new/internal/service"
	"github.com/rakot9/ya-practicum-shortener-url-new/internal/service/txctx"
	"go.uber.org/zap"
)

func (h *Handler) APIShortURL(res http.ResponseWriter, req *http.Request) {
	if !strings.Contains(req.Header.Get("Content-Type"), "application/json") {
		http.Error(res, "Неверный http метод запроса", http.StatusBadRequest)
		return
	}

	var shortURL model.ShortURLRequest
	var buf bytes.Buffer

	req.Body = http.MaxBytesReader(res, req.Body, 1048576)
	defer req.Body.Close()

	_, err := buf.ReadFrom(req.Body)
	if err != nil {
		var maxBytesErr *http.MaxBytesError

		if errors.As(err, &maxBytesErr) {
			http.Error(res, "Request Entity Too Large", http.StatusRequestEntityTooLarge)
			return
		}

		http.Error(res, err.Error(), http.StatusBadRequest)
		return
	}

	// десериализуем JSON
	if err = json.Unmarshal(buf.Bytes(), &shortURL); err != nil {
		http.Error(res, err.Error(), http.StatusBadRequest)
		return
	}

	key, err := h.UrlService.ShortenURL(req.Context(), shortURL.URL, "")

	isSetOriginalURLInStorage := false
	if err != nil {
		if errors.Is(err, service.ErrOriginalURLAlreadyExist) {
			isSetOriginalURLInStorage = true
		}
		if errors.Is(err, service.ErrCountAttemptExceed) {
			h.logger.Error("count attempt (10) exceed for generate key. URL", zap.Error(err))
			http.Error(res, "server error", http.StatusInternalServerError)
			return
		}

		if !isSetOriginalURLInStorage {
			http.Error(res, "internal server error", http.StatusInternalServerError)
			return
		}
	}

	url, err := url.JoinPath(h.flagEnv.FlagRunShorternerAddr, key)

	if err != nil {
		http.Error(res, err.Error(), http.StatusBadRequest)
		return
	}

	var shortURLResponse model.ShortURLResponse
	shortURLResponse.URL = url

	resp, err := json.Marshal(shortURLResponse)
	if err != nil {
		http.Error(res, err.Error(), http.StatusInternalServerError)
		return
	}

	res.Header().Set("Content-Type", "application/json")

	if isSetOriginalURLInStorage {
		res.WriteHeader(http.StatusConflict)
	} else {
		res.WriteHeader(http.StatusCreated)
	}

	res.Write(resp)
}

func (h *Handler) APIShortURLBatch(res http.ResponseWriter, req *http.Request) {
	if !strings.Contains(req.Header.Get("Content-Type"), "application/json") {
		http.Error(res, "Неверный http метод запроса", http.StatusBadRequest)
		return
	}

	var buf bytes.Buffer

	req.Body = http.MaxBytesReader(res, req.Body, 1048576)
	defer req.Body.Close()

	_, err := buf.ReadFrom(req.Body)
	if err != nil {
		var maxBytesErr *http.MaxBytesError

		if errors.As(err, &maxBytesErr) {
			http.Error(res, "Request Entity Too Large", http.StatusRequestEntityTooLarge)
			return
		}

		http.Error(res, err.Error(), http.StatusBadRequest)
		return
	}

	// десериализуем JSON
	var batchRequestItems []model.BatchRequestItem
	if err = json.Unmarshal(buf.Bytes(), &batchRequestItems); err != nil {
		http.Error(res, err.Error(), http.StatusBadRequest)
		return
	}

	if len(batchRequestItems) == 0 {
		http.Error(res, "Список URL пуст", http.StatusBadRequest)
		return
	}

	var BatchShortURLResponseItems []model.BatchResponseItem

	BatchShortURLResponseItems, err = h.UrlService.ShortenBatch(req.Context(), batchRequestItems, h.logger, h.flagEnv.FlagRunShorternerAddr)

	var isSetOriginalURLInStorage = false

	if err != nil {
		var batchErr *service.BatchError

		if errors.As(err, &batchErr) {
			isSetOriginalURLInStorage = batchErr.IsOrigURLInStorage

			if errors.Is(batchErr, service.ErrInternalServerError) || errors.Is(batchErr, service.ErrServerError) {
				http.Error(res, batchErr.Err.Error(), http.StatusInternalServerError)
				return
			}

			if errors.Is(batchErr, service.ErrBadRequest) {
				http.Error(res, batchErr.Err.Error(), http.StatusBadRequest)
				return
			}
		} else {
			if errors.Is(err, txctx.ErrTransaction) {
				http.Error(res, "internal server error", http.StatusInternalServerError)
				return
			} else {
				http.Error(res, err.Error(), http.StatusBadRequest)
				return
			}
		}
	}

	resp, err := json.Marshal(BatchShortURLResponseItems)
	if err != nil {
		http.Error(res, err.Error(), http.StatusInternalServerError)
		return
	}

	res.Header().Set("Content-Type", "application/json")

	if isSetOriginalURLInStorage {
		res.WriteHeader(http.StatusConflict)
	} else {
		res.WriteHeader(http.StatusCreated)
	}

	res.Write(resp)
}

func (h *Handler) APIUserURLs(res http.ResponseWriter, req *http.Request) {

	var BatchResponseUserURLItems []model.BatchResponseUserURLItem

	BatchResponseUserURLItems, err := h.UrlService.GetUserURLs(req.Context(), h.flagEnv.FlagRunShorternerAddr)

	if err != nil {
		http.Error(res, err.Error(), http.StatusInternalServerError)
		return
	}

	res.Header().Set("Content-Type", "application/json")

	if len(BatchResponseUserURLItems) == 0 {
		res.WriteHeader(http.StatusNoContent)
		return
	}

	resp, err := json.Marshal(BatchResponseUserURLItems)
	if err != nil {
		http.Error(res, err.Error(), http.StatusInternalServerError)
		return
	}

	res.WriteHeader(http.StatusOK)
	res.Write(resp)
}

func (h *Handler) APIUserURLsDelete(res http.ResponseWriter, req *http.Request) {
	if !strings.Contains(req.Header.Get("Content-Type"), "application/json") {
		http.Error(res, "Неверный http метод запроса", http.StatusBadRequest)
		return
	}

	var buf bytes.Buffer

	req.Body = http.MaxBytesReader(res, req.Body, 1048576)
	defer req.Body.Close()

	_, err := buf.ReadFrom(req.Body)
	if err != nil {
		var maxBytesErr *http.MaxBytesError

		if errors.As(err, &maxBytesErr) {
			http.Error(res, "Request Entity Too Large", http.StatusRequestEntityTooLarge)
			return
		}

		http.Error(res, err.Error(), http.StatusBadRequest)
		return
	}

	// десериализуем JSON
	var batchRequestItems []string
	if err = json.Unmarshal(buf.Bytes(), &batchRequestItems); err != nil {
		http.Error(res, err.Error(), http.StatusBadRequest)
		return
	}

	if len(batchRequestItems) == 0 {
		http.Error(res, "Список URL пуст", http.StatusBadRequest)
		return
	}

	fmt.Println(batchRequestItems)

	_, err = h.UrlService.DeleteUserURLs(req.Context(), batchRequestItems)

	if err != nil {
		http.Error(res, err.Error(), http.StatusInternalServerError)
		return
	}

	res.WriteHeader(http.StatusAccepted)
}
