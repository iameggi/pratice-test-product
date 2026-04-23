// File: domain/entity/attendance.go
package entity

import "time"

const (
	AttendanceTypeIn  = "IN"
	AttendanceTypeOut = "OUT"
)

type Attendance struct {
	Id        string
	UserId    string
	Type      string
	Latitude  float64
	Longitude float64
	IpAddress string
	UserAgent string
	CreatedAt time.Time
}
