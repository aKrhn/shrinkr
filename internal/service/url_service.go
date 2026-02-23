package service

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"log/slog"
	"math/big"
	"net/url"
	"time"

	"github.com/aKrhn/shrinkr/internal/domain"
	"github.com/aKrhn/shrinkr/internal/repository"
	"github.com/google/uuid"
)

const (
	shortCodeLength = 8
	shortCodeChars  = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	cacheTTL        = 24 * time.Hour
)

type URLService struct {
	urls   repository.URLRepository
	cache  repository.CacheRepository
	logger *slog.Logger
}

type CreateURLInput struct {
	OriginalURL string     `json:"original_url"`
	CustomAlias string     `json:"custom_alias,omitempty"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
	UserID      uuid.UUID  `json:"-"`
}

func NewURLService(urls repository.URLRepository, cache repository.CacheRepository, logger *slog.Logger) *URLService {
	return &URLService{urls: urls, cache: cache, logger: logger}
}

func (s *URLService) Create(ctx context.Context, input CreateURLInput) (*domain.URL, error) {
	if _, err := url.ParseRequestURI(input.OriginalURL); err != nil {
		return nil, domain.ErrInvalidURL
	}

	shortCode := input.CustomAlias
	if shortCode == "" {
		var err error
		shortCode, err = generateShortCode()
		if err != nil {
			return nil, err
		}
	}

	now := time.Now()
	u := &domain.URL{
		ID:          uuid.New(),
		ShortCode:   shortCode,
		OriginalURL: input.OriginalURL,
		UserID:      input.UserID,
		ClickCount:  0,
		IsActive:    true,
		ExpiresAt:   input.ExpiresAt,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.urls.Create(ctx, u); err != nil {
		return nil, err
	}

	s.logger.Info("url created", "short_code", shortCode, "user_id", input.UserID)
	return u, nil
}

func (s *URLService) Resolve(ctx context.Context, shortCode string) (string, error) {
	cached, err := s.cache.Get(ctx, "url:"+shortCode)
	if err == nil && cached != "" {
		go func() {
			_ = s.urls.IncrementClickCount(context.Background(), shortCode)
		}()
		return cached, nil
	}

	u, err := s.urls.GetByShortCode(ctx, shortCode)
	if err != nil {
		return "", err
	}

	if !u.IsActive {
		return "", domain.ErrURLNotFound
	}
	if u.ExpiresAt != nil && u.ExpiresAt.Before(time.Now()) {
		return "", domain.ErrURLExpired
	}

	_ = s.cache.Set(ctx, "url:"+shortCode, u.OriginalURL, cacheTTL)

	go func() {
		_ = s.urls.IncrementClickCount(context.Background(), shortCode)
	}()

	return u.OriginalURL, nil
}

func (s *URLService) GetByID(ctx context.Context, id uuid.UUID, userID uuid.UUID) (*domain.URL, error) {
	u, err := s.urls.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if u.UserID != userID {
		return nil, domain.ErrUnauthorized
	}
	return u, nil
}

func (s *URLService) List(ctx context.Context, userID uuid.UUID, limit, offset int) ([]domain.URL, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	return s.urls.ListByUserID(ctx, userID, limit, offset)
}

func (s *URLService) Update(ctx context.Context, id uuid.UUID, userID uuid.UUID, originalURL string, isActive *bool) (*domain.URL, error) {
	u, err := s.urls.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if u.UserID != userID {
		return nil, domain.ErrUnauthorized
	}

	if originalURL != "" {
		if _, err := url.ParseRequestURI(originalURL); err != nil {
			return nil, domain.ErrInvalidURL
		}
		u.OriginalURL = originalURL
	}
	if isActive != nil {
		u.IsActive = *isActive
	}
	u.UpdatedAt = time.Now()

	if err := s.urls.Update(ctx, u); err != nil {
		return nil, err
	}

	_ = s.cache.Delete(ctx, "url:"+u.ShortCode)
	return u, nil
}

func (s *URLService) Delete(ctx context.Context, id uuid.UUID, userID uuid.UUID) error {
	u, err := s.urls.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if u.UserID != userID {
		return domain.ErrUnauthorized
	}

	if err := s.urls.Delete(ctx, id); err != nil {
		return err
	}

	_ = s.cache.Delete(ctx, "url:"+u.ShortCode)
	s.logger.Info("url deleted", "id", id, "user_id", userID)
	return nil
}

func (s *URLService) GetStats(ctx context.Context, id uuid.UUID, userID uuid.UUID) (json.RawMessage, error) {
	u, err := s.urls.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if u.UserID != userID {
		return nil, domain.ErrUnauthorized
	}

	stats := map[string]interface{}{
		"id":           u.ID,
		"short_code":   u.ShortCode,
		"original_url": u.OriginalURL,
		"click_count":  u.ClickCount,
		"is_active":    u.IsActive,
		"created_at":   u.CreatedAt,
	}
	return json.Marshal(stats)
}

func generateShortCode() (string, error) {
	b := make([]byte, shortCodeLength)
	max := big.NewInt(int64(len(shortCodeChars)))
	for i := range b {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		b[i] = shortCodeChars[n.Int64()]
	}
	return string(b), nil
}
