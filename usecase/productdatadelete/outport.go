package productdatadelete

import "pratice-test/domain/repository"

type Outport interface {
	repository.DeleteProductRepo
}
