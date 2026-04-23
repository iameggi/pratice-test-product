package attendancedatacreate

import "pratice-test/domain/repository"

type Outport interface {
	repository.CreateAttendanceRepo
	repository.GetAttendanceRepo
}
