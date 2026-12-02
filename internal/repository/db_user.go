package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rakot9/ya-practicum-shortener-url-new/internal/model"
	"github.com/rakot9/ya-practicum-shortener-url-new/internal/service/txctx"
	"time"
)

const user_password_stube = "secure_pass"
const user_email_domain_stube = "@test.ru"

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

func (r *UserRepository) querier(ctx context.Context) Querier {
	if tx, ok := txctx.TxFromCtx(ctx); ok {
		// идём в транзакции
		return tx
	}
	// транзакции нет — работаем с пулом напрямую
	return r.pool
}

func (r *UserRepository) FindOrCreateUser(ctx context.Context, uuid string, email string, password string) (*int32, error) {

	query := `INSERT INTO users (uuid, email, password, created_at) VALUES ($1, $2, $3, $4) ON CONFLICT (uuid) DO UPDATE SET uuid = EXCLUDED.uuid RETURNING id`

	var userID int32

	err := r.querier(ctx).QueryRow(ctx, query, uuid, email, password, time.Now().Format("2006-01-02 15:04:05")).Scan(&userID)

	if err != nil {
		fmt.Printf("Error insert user %v", err)
		return nil, fmt.Errorf("не удалось создать запись в таблице users: %w", err)
	}

	return &userID, nil
}

func (r *UserRepository) FindUser(ctx context.Context, userUUID string) (*model.User, error) {
	row := r.querier(ctx).QueryRow(ctx, "SELECT * FROM users WHERE uuid = $1", userUUID)

	var user model.User

	if err := row.Scan(&user.ID, &user.UUID, &user.Email, &user.Password, &user.Token, &user.RefreshToken, &user.CreatedAt, &user.ExpiredAt); err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *UserRepository) CreateUser(ctx context.Context, userUUID string) (*int32, error) {
	new_user_uuid := userUUID
	new_user_email := new_user_uuid + user_email_domain_stube
	new_user_password := user_password_stube

	userID, err := r.FindOrCreateUser(ctx, new_user_uuid, new_user_email, new_user_password)

	if err != nil || userID == nil {
		return nil, fmt.Errorf("error create user %w", err)
	}

	return userID, nil
}
