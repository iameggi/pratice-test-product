package attendancedatacreate

import (
	"context"
)

type Inport interface {
	Execute(ctx context.Context, req InportRequest) (*InportResponse, error)
}

type InportRequest struct {
	UserId    string  `json:"user_id" validate:"required"`
	Latitude  float64 `json:"latitude" validate:"required"`
	Longitude float64 `json:"longitude" validate:"required"`
	IpAddress string
	UserAgent string
}

type InportResponse struct {
	ID   string `json:"id"`
	Type string `json:"type"`
}
