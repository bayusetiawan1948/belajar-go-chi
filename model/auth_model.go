package model

import (
	"context"
	"time"

	"github.com/bayusetiawan1948/belajar-go-chi/database"
)

type Auth struct {
	Id               string    `json:"id"`
	UserId           string    `json:"user_id"`
	RefreshTokenHash string    `json:"refresh_token_hash"`
	DeviceId         string    `json:"device_id"`
	ExpiredAt        time.Time `json:"expired_at"`
	CreatedAt        time.Time `json:"created_at"`
}

type AuthModel interface {
	CreateOrUpdate(ctx context.Context, auth *Auth) (Auth, error)
	Update(ctx context.Context, auth *Auth) error
	Delete(ctx context.Context, userId string) error
}

type authModel struct {
	DB database.DBTX
}

func NewAuthModel(db database.DBTX) AuthModel {
	return &authModel{DB: db}
}

func (m *authModel) CreateOrUpdate(ctx context.Context, auth *Auth) (Auth, error) {
	query := `INSERT INTO session (id, user_id, refresh_token_hash, device_id, expires_at, created_at) VALUES (?, ?, ?, ?, ?, ?) ON DUPLICATE KEY UPDATE 
    refresh_token_hash = VALUES(refresh_token_hash),
    expires_at = VALUES(expires_at)`
	_, err := m.DB.ExecContext(ctx, query, auth.Id, auth.UserId, auth.RefreshTokenHash, auth.DeviceId, auth.ExpiredAt, auth.CreatedAt)
	if err != nil {
		return Auth{}, err
	}
	return Auth{
		Id:               auth.Id,
		UserId:           auth.UserId,
		RefreshTokenHash: auth.RefreshTokenHash,
		DeviceId:         auth.DeviceId,
		ExpiredAt:        auth.ExpiredAt,
		CreatedAt:        auth.CreatedAt,
	}, nil
}

func (m *authModel) Update(ctx context.Context, auth *Auth) error {
	query := `UPDATE session SET refresh_token_hash = ?, expires_at = ? WHERE user_id = ? AND device_id = ?`
	_, err := m.DB.ExecContext(ctx, query, auth.RefreshTokenHash, auth.ExpiredAt, auth.UserId, auth.DeviceId)
	if err != nil {
		return err
	}
	return nil
}

func (m *authModel) Delete(ctx context.Context, deviceId string) error {
	query := `DELETE FROM session WHERE device_id = ?`
	_, err := m.DB.ExecContext(ctx, query, deviceId)
	if err != nil {
		return err
	}
	return nil
}
