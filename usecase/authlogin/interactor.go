package authlogin

import (
	"context"
	"pratice-test/domain/domerror"
	"pratice-test/pkg/jwtutil"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type interactor struct {
	outport       Outport
	jwtSecret     string
	jwtExpiration time.Duration
}

func NewUsecase(outport Outport, jwtSecret string, jwtExpiration time.Duration) Inport {
	return &interactor{
		outport:       outport,
		jwtSecret:     jwtSecret,
		jwtExpiration: jwtExpiration,
	}
}

func (i *interactor) Execute(ctx context.Context, req InportRequest) (*InportResponse, error) {
	user, err := i.outport.GetUserByEmail(ctx, req.Email)
	if err != nil {
		return nil, domerror.ErrEmailOrPasswordIncorrect
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		return nil, domerror.ErrEmailOrPasswordIncorrect
	}

	token, err := jwtutil.GenerateToken(user.ID, "user", i.jwtSecret, i.jwtExpiration)
	if err != nil {
		return nil, domerror.ErrFailedToCreateAuthentication
	}

	return &InportResponse{Token: token}, nil
}
