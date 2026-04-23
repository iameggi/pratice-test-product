package repository

import (
	"context"
	"pratice-test/domain/entity"
)

type CreateAttendanceRepo interface {
	SaveAttendance(ctx context.Context, attendance *entity.Attendance) error
}

type GetAttendanceRepo interface {
	GetLastAttendanceToday(ctx context.Context, userId string) (*entity.Attendance, error)
}
