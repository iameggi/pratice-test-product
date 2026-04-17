package typeproductdataread

import "pratice-test/domain/repository"

type Outport interface {
	repository.GetTypeProductRepo
	repository.HelperTypeProductRepo
}
