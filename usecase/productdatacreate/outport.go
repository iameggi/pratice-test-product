package productdatacreate

import "pratice-test/domain/repository"

type Outport interface {
	repository.CreateProductRepo
	repository.GetTypeProductRepo
}
