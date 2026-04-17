package authregistration

import (
	"context"
	"errors"

	"pratice-test/domain/entity"

	"golang.org/x/crypto/bcrypt"
)

type interactor struct {
	outport Outport
}

func NewUsecase(outport Outport) Inport {
	return &interactor{outport: outport}
}

func (i *interactor) Execute(ctx context.Context, req InportRequest) (*InportResponse, error) {
	if req.Email == "" || req.Password == "" {
		return nil, errors.New("email dan password tidak boleh kosong")
	}

	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("gagal memproses password")
	}

	newUser := &entity.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: string(hashedBytes),
	}

	err = i.outport.SaveUser(ctx, newUser)
	if err != nil {
		return nil, err
	}

	return &InportResponse{
		ID:    newUser.ID,
		Name:  newUser.Name,
		Email: newUser.Email,
	}, nil
}
