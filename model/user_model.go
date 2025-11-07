package model

import (
	"context"
	"fmt"
	"time"

	"github.com/bayusetiawan1948/belajar-go-chi/database"
)

type User struct {
	Id           int64     `json:"id"`
	Name         string    `json:"name"`
	PasswordHash string    `json:"password_hash"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	IsActive     bool      `json:"is_active"`
}

type UserModel interface {
	FindAll(ctx context.Context, identifier string, sortBy string, sortOrder string) ([]User, error)
}

type userModel struct {
	DB database.DBTX
}

func NewUserModel(db database.DBTX) UserModel {
	return &userModel{DB: db}
}

func (m *userModel) FindAll(ctx context.Context, identifier string, column string, direction string) ([]User, error) {
	query := fmt.Sprintf(`SELECT id, name, password_hash, created_at, updated_at, is_active FROM user 
    WHERE id = ? OR name LIKE ? 
    ORDER BY %s %s`, column, direction)
	rows, err := m.DB.QueryContext(ctx, query, identifier, "%"+identifier+"%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var b User
		if err := rows.Scan(&b.Id, &b.Name, &b.PasswordHash, &b.CreatedAt, &b.UpdatedAt, &b.IsActive); err != nil {
			return nil, err
		}
		users = append(users, b)
	}
	return users, nil
}
