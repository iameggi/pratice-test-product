package authregistration

import (
	"pratice-test/domain/repository"
)

type Outport interface {
	repository.SaveUserRepo
}
