package attendancedatacreate

import (
	"context"
	"errors"
	"pratice-test/domain/entity"
	"time"
)

type interactor struct {
	outport Outport
}

func NewUsecase(o Outport) Inport {
	return &interactor{outport: o}
}

func (i *interactor) Execute(ctx context.Context, req InportRequest) (*InportResponse, error) {
	lastAtt, err := i.outport.GetLastAttendanceToday(ctx, req.UserId)
	if err != nil {
		return nil, err
	}

	newType := entity.AttendanceTypeIn

	if lastAtt != nil {

		durationSec := time.Now().Sub(lastAtt.CreatedAt).Seconds()
		if durationSec < 240 {
			return nil, errors.New("Sistem mendeteksi spam. Tunggu 2 menit sebelum update absen keluar.")
		}

		newType = entity.AttendanceTypeOut
	}

	newAttendance := &entity.Attendance{
		UserId:    req.UserId,
		Type:      newType,
		Latitude:  req.Latitude,
		Longitude: req.Longitude,
		IpAddress: req.IpAddress,
		UserAgent: req.UserAgent,
	}

	err = i.outport.SaveAttendance(ctx, newAttendance)
	if err != nil {
		return nil, err
	}

	return &InportResponse{
		ID:   newAttendance.Id,
		Type: newAttendance.Type,
	}, nil
}
