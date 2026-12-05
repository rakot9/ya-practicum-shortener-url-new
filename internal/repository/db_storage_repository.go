package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rakot9/ya-practicum-shortener-url-new/internal/model"
	"github.com/rakot9/ya-practicum-shortener-url-new/internal/service/task"
	"github.com/rakot9/ya-practicum-shortener-url-new/internal/service/txctx"
	"time"
)

var ErrShortURLConflict = errors.New("short url already exists")

type Querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
}

type DBStorageRepository struct {
	pool *pgxpool.Pool
}

func NewDBStorgeRepository(pool *pgxpool.Pool) (*DBStorageRepository, error) {
	return &DBStorageRepository{
		pool: pool,
	}, nil
}

func (r *DBStorageRepository) querier(ctx context.Context) Querier {
	if tx, ok := txctx.TxFromCtx(ctx); ok {
		// идём в транзакции
		return tx
	}
	// транзакции нет — работаем с пулом напрямую
	return r.pool
}

func (r *DBStorageRepository) Save(ctx context.Context, key string, URL string, correlationID string, userID *int32) (string, error) {
	idV4 := uuid.New()

	var CorrelationIDDBValue *string

	if correlationID != "" {
		CorrelationIDDBValue = &correlationID
	}

	query := `INSERT INTO shortener (uuid, correlation_id, short_url, original_url, created_at, user_id) VALUES ($1, $2, $3, $4, $5, $6) ON CONFLICT (original_url) DO UPDATE SET original_url = EXCLUDED.original_url RETURNING short_url`

	var shortURL string

	err := r.querier(ctx).QueryRow(ctx, query, idV4, CorrelationIDDBValue, key, URL, time.Now().Format("2006-01-02 15:04:05"), userID).Scan(&shortURL)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			// Код 23505 — нарушение уникальности (pgerrcode.UniqueViolation)
			if pgErr.Code == pgerrcode.UniqueViolation {
				switch pgErr.ConstraintName {
				case "shortener_short_url_key":
					return shortURL, ErrShortURLConflict
				default:
					return "", fmt.Errorf("конфликт уникальности по полю %s: %w", pgErr.ConstraintName, err)
				}
			}
		}

		fmt.Printf("In Save error %v", err)

		return "", fmt.Errorf("не удалось создать запись в таблицы сокращения url: %w", err)
	}

	return shortURL, nil
}

func (r *DBStorageRepository) Find(ctx context.Context, key string) (string, bool, error) {
	row := r.querier(ctx).QueryRow(ctx,
		"SELECT original_url, is_deleted FROM shortener WHERE short_url = $1 ORDER BY created_at DESC", key)

	// готовим переменную для чтения результата
	var URL sql.NullString
	var IsDeleted = false

	err := row.Scan(&URL, &IsDeleted)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", false, fmt.Errorf("%w", ErrNotFound)
		}
		return "", false, fmt.Errorf("%w", ErrNotFound)
	}
	if URL.Valid {
		return URL.String, IsDeleted, nil
	}

	return "", false, nil
}

func (r *DBStorageRepository) FindByOriginalURL(ctx context.Context, URL string) (string, error) {
	row := r.querier(ctx).QueryRow(ctx,
		"SELECT short_url FROM shortener WHERE original_url = $1 ORDER BY created_at DESC", URL)

	// готовим переменную для чтения результата
	var shortURL sql.NullString
	err := row.Scan(&shortURL)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", fmt.Errorf("%w", ErrNotFound)
		}
		return "", fmt.Errorf("%w", ErrNotFound)
	}
	if shortURL.Valid {
		return shortURL.String, nil
	}

	return "", nil
}

func (r *DBStorageRepository) Close() error {
	defer r.pool.Close()
	return nil
}

func (r *DBStorageRepository) FindUserURLs(ctx context.Context, userID *int32) ([]model.Shortener, error) {

	rows, err := r.querier(ctx).Query(ctx, "SELECT id, uuid, correlation_id, short_url, original_url, created_at, user_id FROM shortener WHERE user_id = $1 ORDER BY created_at DESC", userID)

	if err != nil {
		return nil, fmt.Errorf("%w", err)
	}

	defer rows.Close()

	var userURLs []model.Shortener

	for rows.Next() {
		var userURL model.Shortener
		if err := rows.Scan(&userURL.ID, &userURL.UUID, &userURL.CorrelationID, &userURL.ShortURL, &userURL.OriginalURL, &userURL.CreatedAt, &userURL.UserID); err != nil {
			return nil, err
		}
		userURLs = append(userURLs, userURL)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return userURLs, nil
}

func (r *DBStorageRepository) DeleteUserURLs(ctx context.Context, tasks []task.DeleteTask) error {
	if len(tasks) == 0 {
		return nil
	}

	userIDs := make([]int32, len(tasks))
	shortURLs := make([]string, len(tasks))

	for i, task := range tasks {
		userIDs[i] = *task.UserID
		shortURLs[i] = task.ShortURL
	}

	query := `
		UPDATE shortener AS u
		SET is_deleted = true
		FROM (
			SELECT unnest($1::int4[]) AS user_id,
			       unnest($2::text[]) AS short_url
		) AS batch
		WHERE u.user_id = batch.user_id
		  AND u.short_url = batch.short_url
		  AND u.is_deleted = false;
	`

	_, err := r.querier(ctx).Exec(ctx, query, userIDs, shortURLs)
	return err
}
