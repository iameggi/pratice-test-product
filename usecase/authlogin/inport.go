package authlogin

import (
	"context"
)

type Inport interface {
	Execute(ctx context.Context, req InportRequest) (*InportResponse, error)
}

type InportRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type InportResponse struct {
	Token string `json:"token"`
}
