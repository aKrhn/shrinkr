package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/aKrhn/shrinkr/internal/domain"
	"github.com/aKrhn/shrinkr/internal/handler/middleware"
	"github.com/aKrhn/shrinkr/internal/handler/response"
	"github.com/aKrhn/shrinkr/internal/service"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type URLHandler struct {
	urls *service.URLService
}

func NewURLHandler(urls *service.URLService) *URLHandler {
	return &URLHandler{urls: urls}
}

type createURLRequest struct {
	OriginalURL string `json:"original_url"`
	CustomAlias string `json:"custom_alias,omitempty"`
}

type updateURLRequest struct {
	OriginalURL string `json:"original_url,omitempty"`
	IsActive    *bool  `json:"is_active,omitempty"`
}

func (h *URLHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req createURLRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.OriginalURL == "" {
		response.Error(w, http.StatusBadRequest, "original_url is required")
		return
	}

	url, err := h.urls.Create(r.Context(), service.CreateURLInput{
		OriginalURL: req.OriginalURL,
		CustomAlias: req.CustomAlias,
		UserID:      userID,
	})
	if err != nil {
		handleURLError(w, err)
		return
	}

	response.JSON(w, http.StatusCreated, url)
}

func (h *URLHandler) Redirect(w http.ResponseWriter, r *http.Request) {
	shortCode := chi.URLParam(r, "shortCode")

	originalURL, err := h.urls.Resolve(r.Context(), shortCode)
	if err != nil {
		if errors.Is(err, domain.ErrURLNotFound) {
			response.Error(w, http.StatusNotFound, "url not found")
			return
		}
		if errors.Is(err, domain.ErrURLExpired) {
			response.Error(w, http.StatusGone, "url has expired")
			return
		}
		response.Error(w, http.StatusInternalServerError, "failed to resolve url")
		return
	}

	http.Redirect(w, r, originalURL, http.StatusMovedPermanently)
}

func (h *URLHandler) Get(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid url id")
		return
	}

	url, err := h.urls.GetByID(r.Context(), id, userID)
	if err != nil {
		handleURLError(w, err)
		return
	}

	response.JSON(w, http.StatusOK, url)
}

func (h *URLHandler) List(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r)

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	urls, err := h.urls.List(r.Context(), userID, limit, offset)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to list urls")
		return
	}

	if urls == nil {
		urls = []domain.URL{}
	}
	response.JSON(w, http.StatusOK, urls)
}

func (h *URLHandler) Update(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid url id")
		return
	}

	var req updateURLRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	url, err := h.urls.Update(r.Context(), id, userID, req.OriginalURL, req.IsActive)
	if err != nil {
		handleURLError(w, err)
		return
	}

	response.JSON(w, http.StatusOK, url)
}

func (h *URLHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid url id")
		return
	}

	if err := h.urls.Delete(r.Context(), id, userID); err != nil {
		handleURLError(w, err)
		return
	}

	response.Message(w, http.StatusOK, "url deleted")
}

func (h *URLHandler) Stats(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid url id")
		return
	}

	stats, err := h.urls.GetStats(r.Context(), id, userID)
	if err != nil {
		handleURLError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(stats)
}

func getUserID(r *http.Request) uuid.UUID {
	val := r.Context().Value(middleware.UserIDKey)
	if val == nil {
		return uuid.Nil
	}
	id, err := uuid.Parse(val.(string))
	if err != nil {
		return uuid.Nil
	}
	return id
}

func handleURLError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrURLNotFound):
		response.Error(w, http.StatusNotFound, "url not found")
	case errors.Is(err, domain.ErrInvalidURL):
		response.Error(w, http.StatusBadRequest, "invalid url format")
	case errors.Is(err, domain.ErrShortCodeTaken):
		response.Error(w, http.StatusConflict, "short code already taken")
	case errors.Is(err, domain.ErrUnauthorized):
		response.Error(w, http.StatusForbidden, "forbidden")
	case errors.Is(err, domain.ErrURLExpired):
		response.Error(w, http.StatusGone, "url has expired")
	default:
		response.Error(w, http.StatusInternalServerError, "internal server error")
	}
}
