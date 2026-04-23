// File: gateway/attendance_gateway.go
package gateway

import (
	"context"
	"database/sql"
	"pratice-test/domain/entity"
	"pratice-test/pkg/logger"
	"time"

	"github.com/google/uuid"
)

func (g *Gateway) GetLastAttendanceToday(ctx context.Context, userId string) (*entity.Attendance, error) {
	logger.Info(ctx, "Called impl repository get last attendance today", "userId>>", userId)

	now := time.Now()

	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	endOfToday := startOfDay.Add(24 * time.Hour)

	query := `
            SELECT id, user_id, type, created_at 
            FROM attendances 
            WHERE user_id = ? AND created_at >= ? AND created_at < ?
            ORDER BY created_at DESC 
            LIMIT 1
      `

	var att entity.Attendance

	err := g.db.QueryRowContext(ctx, query, userId, startOfDay, endOfToday).Scan(
		&att.Id, &att.UserId, &att.Type, &att.CreatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &att, nil
}

func (g *Gateway) SaveAttendance(ctx context.Context, attendance *entity.Attendance) error {
	logger.Info(ctx, "Called impl repository save attendance", "userId>>", attendance.UserId, "type>>", attendance.Type)

	attendance.Id = uuid.New().String()
	attendance.CreatedAt = time.Now()

	query := `
            INSERT INTO attendances 
            (id, user_id, type, latitude, longitude, ip_address, user_agent, created_at) 
            VALUES (?, ?, ?, ?, ?, ?, ?, ?)
      `

	_, err := g.db.ExecContext(ctx, query,
		attendance.Id,
		attendance.UserId,
		attendance.Type,
		attendance.Latitude,
		attendance.Longitude,
		attendance.IpAddress,
		attendance.UserAgent,
		attendance.CreatedAt,
	)

	if err != nil {
		return err
	}

	return nil
}
