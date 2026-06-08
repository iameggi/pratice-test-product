package productrecommendation

import (
	"pratice-test/domain/repository"
)

type Outport interface {
	repository.ReadProductRepo
	repository.SearchSimilarProductsRepo
}
