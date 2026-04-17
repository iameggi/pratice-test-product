package gateway

import (
	"context"
	"database/sql"
	"errors"
	"pratice-test/domain/entity"
)

func (g *Gateway) SaveUser(ctx context.Context, user *entity.User) error {
	query := `INSERT INTO users (name, email, password) VALUES (?, ?, ?)`
	result, err := g.db.ExecContext(ctx, query, user.Name, user.Email, user.Password)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	user.ID = id
	return nil
}

func (g *Gateway) GetUserByEmail(ctx context.Context, email string) (*entity.User, error) {
	query := `SELECT id, name, email, password FROM users WHERE email = ?`
	var u entity.User
	err := g.db.QueryRowContext(ctx, query, email).Scan(&u.ID, &u.Name, &u.Email, &u.Password)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("user tidak ditemukan")
		}
		return nil, err
	}
	return &u, nil
}
