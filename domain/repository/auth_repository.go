package repository

import (
	"context"
	"pratice-test/domain/entity"
)

type GetAuthRepo interface {
	GetUserByEmail(ctx context.Context, email string) (*entity.User, error)
}

type SaveUserRepo interface {
	SaveUser(ctx context.Context, doctor *entity.User) error
}
