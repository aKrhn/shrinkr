package service

import (
	"context"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/aKrhn/shrinkr/internal/domain"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// Mock URLRepository
type mockURLRepo struct {
	mock.Mock
}

func (m *mockURLRepo) Create(ctx context.Context, url *domain.URL) error {
	return m.Called(ctx, url).Error(0)
}

func (m *mockURLRepo) GetByShortCode(ctx context.Context, shortCode string) (*domain.URL, error) {
	args := m.Called(ctx, shortCode)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.URL), args.Error(1)
}

func (m *mockURLRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.URL, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.URL), args.Error(1)
}

func (m *mockURLRepo) ListByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]domain.URL, error) {
	args := m.Called(ctx, userID, limit, offset)
	return args.Get(0).([]domain.URL), args.Error(1)
}

func (m *mockURLRepo) Update(ctx context.Context, url *domain.URL) error {
	return m.Called(ctx, url).Error(0)
}

func (m *mockURLRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return m.Called(ctx, id).Error(0)
}

func (m *mockURLRepo) IncrementClickCount(ctx context.Context, shortCode string) error {
	return m.Called(ctx, shortCode).Error(0)
}

// Mock CacheRepository
type mockCache struct {
	mock.Mock
}

func (m *mockCache) Get(ctx context.Context, key string) (string, error) {
	args := m.Called(ctx, key)
	return args.String(0), args.Error(1)
}

func (m *mockCache) Set(ctx context.Context, key string, value string, ttl time.Duration) error {
	return m.Called(ctx, key, value, ttl).Error(0)
}

func (m *mockCache) Delete(ctx context.Context, key string) error {
	return m.Called(ctx, key).Error(0)
}

func newTestLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
}

func TestURLService_Create(t *testing.T) {
	tests := []struct {
		name      string
		input     CreateURLInput
		setupMock func(*mockURLRepo, *mockCache)
		wantErr   error
	}{
		{
			name: "creates url successfully",
			input: CreateURLInput{
				OriginalURL: "https://example.com",
				UserID:      uuid.New(),
			},
			setupMock: func(repo *mockURLRepo, cache *mockCache) {
				repo.On("Create", mock.Anything, mock.AnythingOfType("*domain.URL")).Return(nil)
			},
			wantErr: nil,
		},
		{
			name: "rejects invalid url",
			input: CreateURLInput{
				OriginalURL: "not-a-url",
				UserID:      uuid.New(),
			},
			setupMock: func(repo *mockURLRepo, cache *mockCache) {},
			wantErr:   domain.ErrInvalidURL,
		},
		{
			name: "creates url with custom alias",
			input: CreateURLInput{
				OriginalURL: "https://example.com",
				CustomAlias: "myalias",
				UserID:      uuid.New(),
			},
			setupMock: func(repo *mockURLRepo, cache *mockCache) {
				repo.On("Create", mock.Anything, mock.MatchedBy(func(u *domain.URL) bool {
					return u.ShortCode == "myalias"
				})).Return(nil)
			},
			wantErr: nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := new(mockURLRepo)
			cache := new(mockCache)
			tc.setupMock(repo, cache)

			svc := NewURLService(repo, cache, newTestLogger())
			url, err := svc.Create(context.Background(), tc.input)

			if tc.wantErr != nil {
				assert.ErrorIs(t, err, tc.wantErr)
				assert.Nil(t, url)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, url)
				assert.Equal(t, tc.input.OriginalURL, url.OriginalURL)
			}
			repo.AssertExpectations(t)
		})
	}
}

func TestURLService_Resolve(t *testing.T) {
	tests := []struct {
		name      string
		shortCode string
		setupMock func(*mockURLRepo, *mockCache)
		wantURL   string
		wantErr   error
	}{
		{
			name:      "resolves from cache",
			shortCode: "abc123",
			setupMock: func(repo *mockURLRepo, cache *mockCache) {
				cache.On("Get", mock.Anything, "url:abc123").Return("https://cached.com", nil)
				repo.On("IncrementClickCount", mock.Anything, "abc123").Return(nil)
			},
			wantURL: "https://cached.com",
			wantErr: nil,
		},
		{
			name:      "resolves from db on cache miss",
			shortCode: "xyz789",
			setupMock: func(repo *mockURLRepo, cache *mockCache) {
				cache.On("Get", mock.Anything, "url:xyz789").Return("", nil)
				repo.On("GetByShortCode", mock.Anything, "xyz789").Return(&domain.URL{
					OriginalURL: "https://fromdb.com",
					IsActive:    true,
					ShortCode:   "xyz789",
				}, nil)
				cache.On("Set", mock.Anything, "url:xyz789", "https://fromdb.com", cacheTTL).Return(nil)
				repo.On("IncrementClickCount", mock.Anything, "xyz789").Return(nil)
			},
			wantURL: "https://fromdb.com",
			wantErr: nil,
		},
		{
			name:      "returns error for not found",
			shortCode: "notfound",
			setupMock: func(repo *mockURLRepo, cache *mockCache) {
				cache.On("Get", mock.Anything, "url:notfound").Return("", nil)
				repo.On("GetByShortCode", mock.Anything, "notfound").Return(nil, domain.ErrURLNotFound)
			},
			wantURL: "",
			wantErr: domain.ErrURLNotFound,
		},
		{
			name:      "returns error for inactive url",
			shortCode: "inactive",
			setupMock: func(repo *mockURLRepo, cache *mockCache) {
				cache.On("Get", mock.Anything, "url:inactive").Return("", nil)
				repo.On("GetByShortCode", mock.Anything, "inactive").Return(&domain.URL{
					OriginalURL: "https://inactive.com",
					IsActive:    false,
					ShortCode:   "inactive",
				}, nil)
			},
			wantURL: "",
			wantErr: domain.ErrURLNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := new(mockURLRepo)
			cache := new(mockCache)
			tc.setupMock(repo, cache)

			svc := NewURLService(repo, cache, newTestLogger())
			url, err := svc.Resolve(context.Background(), tc.shortCode)

			if tc.wantErr != nil {
				assert.ErrorIs(t, err, tc.wantErr)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tc.wantURL, url)
			}
		})
	}
}

func TestURLService_Delete(t *testing.T) {
	userID := uuid.New()
	urlID := uuid.New()

	tests := []struct {
		name      string
		urlID     uuid.UUID
		userID    uuid.UUID
		setupMock func(*mockURLRepo, *mockCache)
		wantErr   error
	}{
		{
			name:   "deletes own url",
			urlID:  urlID,
			userID: userID,
			setupMock: func(repo *mockURLRepo, cache *mockCache) {
				repo.On("GetByID", mock.Anything, urlID).Return(&domain.URL{
					ID:        urlID,
					UserID:    userID,
					ShortCode: "test123",
				}, nil)
				repo.On("Delete", mock.Anything, urlID).Return(nil)
				cache.On("Delete", mock.Anything, "url:test123").Return(nil)
			},
			wantErr: nil,
		},
		{
			name:   "rejects deleting other users url",
			urlID:  urlID,
			userID: uuid.New(),
			setupMock: func(repo *mockURLRepo, cache *mockCache) {
				repo.On("GetByID", mock.Anything, urlID).Return(&domain.URL{
					ID:     urlID,
					UserID: userID,
				}, nil)
			},
			wantErr: domain.ErrUnauthorized,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := new(mockURLRepo)
			cache := new(mockCache)
			tc.setupMock(repo, cache)

			svc := NewURLService(repo, cache, newTestLogger())
			err := svc.Delete(context.Background(), tc.urlID, tc.userID)

			if tc.wantErr != nil {
				assert.ErrorIs(t, err, tc.wantErr)
			} else {
				assert.NoError(t, err)
			}
			repo.AssertExpectations(t)
		})
	}
}
