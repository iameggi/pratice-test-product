package productdataupdate

import "pratice-test/domain/repository"

type Outport interface {
	repository.UpdateProductRepo
	repository.GetTypeProductRepo
}
