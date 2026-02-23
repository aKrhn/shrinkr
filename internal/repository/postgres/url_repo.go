package postgres

import (
	"context"
	"errors"

	"github.com/aKrhn/shrinkr/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type URLRepository struct {
	pool *pgxpool.Pool
}

func NewURLRepository(pool *pgxpool.Pool) *URLRepository {
	return &URLRepository{pool: pool}
}

func (r *URLRepository) Create(ctx context.Context, url *domain.URL) error {
	query := `
		INSERT INTO urls (id, short_code, original_url, user_id, click_count, is_active, expires_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`

	_, err := r.pool.Exec(ctx, query,
		url.ID, url.ShortCode, url.OriginalURL, url.UserID,
		url.ClickCount, url.IsActive, url.ExpiresAt,
		url.CreatedAt, url.UpdatedAt,
	)
	return err
}

func (r *URLRepository) GetByShortCode(ctx context.Context, shortCode string) (*domain.URL, error) {
	query := `
		SELECT id, short_code, original_url, user_id, click_count, is_active, expires_at, created_at, updated_at
		FROM urls WHERE short_code = $1`

	url := &domain.URL{}
	err := r.pool.QueryRow(ctx, query, shortCode).Scan(
		&url.ID, &url.ShortCode, &url.OriginalURL, &url.UserID,
		&url.ClickCount, &url.IsActive, &url.ExpiresAt,
		&url.CreatedAt, &url.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrURLNotFound
	}
	return url, err
}

func (r *URLRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.URL, error) {
	query := `
		SELECT id, short_code, original_url, user_id, click_count, is_active, expires_at, created_at, updated_at
		FROM urls WHERE id = $1`

	url := &domain.URL{}
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&url.ID, &url.ShortCode, &url.OriginalURL, &url.UserID,
		&url.ClickCount, &url.IsActive, &url.ExpiresAt,
		&url.CreatedAt, &url.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrURLNotFound
	}
	return url, err
}

func (r *URLRepository) ListByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]domain.URL, error) {
	query := `
		SELECT id, short_code, original_url, user_id, click_count, is_active, expires_at, created_at, updated_at
		FROM urls WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`

	rows, err := r.pool.Query(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var urls []domain.URL
	for rows.Next() {
		var url domain.URL
		if err := rows.Scan(
			&url.ID, &url.ShortCode, &url.OriginalURL, &url.UserID,
			&url.ClickCount, &url.IsActive, &url.ExpiresAt,
			&url.CreatedAt, &url.UpdatedAt,
		); err != nil {
			return nil, err
		}
		urls = append(urls, url)
	}
	return urls, rows.Err()
}

func (r *URLRepository) Update(ctx context.Context, url *domain.URL) error {
	query := `
		UPDATE urls SET original_url = $1, is_active = $2, expires_at = $3, updated_at = $4
		WHERE id = $5`

	_, err := r.pool.Exec(ctx, query, url.OriginalURL, url.IsActive, url.ExpiresAt, url.UpdatedAt, url.ID)
	return err
}

func (r *URLRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM urls WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, id)
	return err
}

func (r *URLRepository) IncrementClickCount(ctx context.Context, shortCode string) error {
	query := `UPDATE urls SET click_count = click_count + 1 WHERE short_code = $1`
	_, err := r.pool.Exec(ctx, query, shortCode)
	return err
}
