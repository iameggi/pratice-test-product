package handler

import (
	"pratice-test/usecase/authlogin"
	"pratice-test/usecase/authregistration"
	"pratice-test/usecase/productdatacreate"
	"pratice-test/usecase/productdatadelete"
	"pratice-test/usecase/productdataread"
	"pratice-test/usecase/productdatareadone"
	"pratice-test/usecase/productdataupdate"
	"pratice-test/usecase/productrecommendation"
	"pratice-test/usecase/typeproductdatacreate"
	"pratice-test/usecase/typeproductdatadelete"
	"pratice-test/usecase/typeproductdataread"
	"pratice-test/usecase/typeproductdatareadone"
	"pratice-test/usecase/typeproductdataupdate"

	"github.com/gin-gonic/gin"
)

type Router struct {
	Router *gin.Engine

	AuthLoginInport        authlogin.Inport
	AuthRegistrationInport authregistration.Inport

	CreateProductInport         productdatacreate.Inport
	ReadOneProductInport        productdatareadone.Inport
	ReadAllProductInport        productdataread.Inport
	UpdateProductInport         productdataupdate.Inport
	DeleteProductInport         productdatadelete.Inport
	ProductRecommendationInport productrecommendation.Inport

	CreateTypeProductInport  typeproductdatacreate.Inport
	ReadAllTypeProductInport typeproductdataread.Inport
	ReadOneTypeProductInport typeproductdatareadone.Inport
	UpdateTypeProductInport  typeproductdataupdate.Inport
	DeleteTypeProductInport  typeproductdatadelete.Inport
}
