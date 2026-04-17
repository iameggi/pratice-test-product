package productdataread

import (
	"pratice-test/domain/repository"
)

type Outport interface {
	repository.ReadProductRepo
	repository.HelperProductRepo
}
