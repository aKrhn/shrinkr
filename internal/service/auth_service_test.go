package service

import (
	"context"
	"testing"

	"github.com/aKrhn/shrinkr/internal/domain"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"golang.org/x/crypto/bcrypt"
)

// Mock UserRepository
type mockUserRepo struct {
	mock.Mock
}

func (m *mockUserRepo) Create(ctx context.Context, user *domain.User) error {
	return m.Called(ctx, user).Error(0)
}

func (m *mockUserRepo) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *mockUserRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func TestAuthService_Register(t *testing.T) {
	tests := []struct {
		name      string
		email     string
		password  string
		setupMock func(*mockUserRepo)
		wantErr   error
	}{
		{
			name:     "registers successfully",
			email:    "test@example.com",
			password: "password123",
			setupMock: func(repo *mockUserRepo) {
				repo.On("Create", mock.Anything, mock.AnythingOfType("*domain.User")).Return(nil)
			},
			wantErr: nil,
		},
		{
			name:     "rejects duplicate email",
			email:    "existing@example.com",
			password: "password123",
			setupMock: func(repo *mockUserRepo) {
				repo.On("Create", mock.Anything, mock.AnythingOfType("*domain.User")).Return(domain.ErrUserExists)
			},
			wantErr: domain.ErrUserExists,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := new(mockUserRepo)
			tc.setupMock(repo)

			svc := NewAuthService(repo, "test-secret", 900000000000, newTestLogger())
			user, err := svc.Register(context.Background(), tc.email, tc.password)

			if tc.wantErr != nil {
				assert.ErrorIs(t, err, tc.wantErr)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tc.email, user.Email)
				assert.NotEmpty(t, user.PasswordHash)
			}
			repo.AssertExpectations(t)
		})
	}
}

func TestAuthService_Login(t *testing.T) {
	hashedPw, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	testUser := &domain.User{
		ID:           uuid.New(),
		Email:        "test@example.com",
		PasswordHash: string(hashedPw),
	}

	tests := []struct {
		name      string
		email     string
		password  string
		setupMock func(*mockUserRepo)
		wantErr   error
	}{
		{
			name:     "login successfully",
			email:    "test@example.com",
			password: "password123",
			setupMock: func(repo *mockUserRepo) {
				repo.On("GetByEmail", mock.Anything, "test@example.com").Return(testUser, nil)
			},
			wantErr: nil,
		},
		{
			name:     "wrong password",
			email:    "test@example.com",
			password: "wrongpassword",
			setupMock: func(repo *mockUserRepo) {
				repo.On("GetByEmail", mock.Anything, "test@example.com").Return(testUser, nil)
			},
			wantErr: domain.ErrInvalidCreds,
		},
		{
			name:     "user not found",
			email:    "nonexistent@example.com",
			password: "password123",
			setupMock: func(repo *mockUserRepo) {
				repo.On("GetByEmail", mock.Anything, "nonexistent@example.com").Return(nil, domain.ErrInvalidCreds)
			},
			wantErr: domain.ErrInvalidCreds,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := new(mockUserRepo)
			tc.setupMock(repo)

			svc := NewAuthService(repo, "test-secret", 900000000000, newTestLogger())
			token, err := svc.Login(context.Background(), tc.email, tc.password)

			if tc.wantErr != nil {
				assert.ErrorIs(t, err, tc.wantErr)
				assert.Nil(t, token)
			} else {
				assert.NoError(t, err)
				assert.NotEmpty(t, token.AccessToken)
			}
			repo.AssertExpectations(t)
		})
	}
}

func TestAuthService_ValidateToken(t *testing.T) {
	repo := new(mockUserRepo)
	svc := NewAuthService(repo, "test-secret", 900000000000, newTestLogger())

	// Register and login to get a valid token
	repo.On("Create", mock.Anything, mock.Anything).Return(nil)
	repo.On("GetByEmail", mock.Anything, "test@example.com").Return(nil, nil)

	t.Run("valid token", func(t *testing.T) {
		hashedPw, _ := bcrypt.GenerateFromPassword([]byte("pass"), bcrypt.DefaultCost)
		repo2 := new(mockUserRepo)
		repo2.On("GetByEmail", mock.Anything, "test@example.com").Return(&domain.User{
			ID:           uuid.New(),
			Email:        "test@example.com",
			PasswordHash: string(hashedPw),
		}, nil)

		svc2 := NewAuthService(repo2, "test-secret", 900000000000, newTestLogger())
		token, err := svc2.Login(context.Background(), "test@example.com", "pass")
		assert.NoError(t, err)

		claims, err := svc2.ValidateToken(token.AccessToken)
		assert.NoError(t, err)
		assert.Equal(t, "test@example.com", claims.Email)
	})

	t.Run("invalid token", func(t *testing.T) {
		claims, err := svc.ValidateToken("invalid-token")
		assert.ErrorIs(t, err, domain.ErrUnauthorized)
		assert.Nil(t, claims)
	})
}
