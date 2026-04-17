package productdatacreate_test

import (
	"context"
	"errors"
	"testing"

	"pratice-test/domain/domerror"
	"pratice-test/domain/entity"
	mockproductdatacreate "pratice-test/mocks/productdatacreate"
	"pratice-test/usecase/productdatacreate"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func setup(t *testing.T) (*mockproductdatacreate.MockOutport, productdatacreate.Inport) {
	ctrl := gomock.NewController(t)
	mock := mockproductdatacreate.NewMockOutport(ctrl)
	usecase := productdatacreate.NewUsecase(mock)
	return mock, usecase
}

func TestExecute_Success(t *testing.T) {
	mock, uc := setup(t)
	ctx := context.Background()

	req := productdatacreate.InportRequest{}
	req.SKU = "SKU-001"
	req.Name = "Produk Test"
	req.TypeProductID = 1
	req.Description = "Deskripsi produk"
	req.Unit = "pcs"
	req.Stock = 10
	req.Price = 50000

	// expecc
	mock.EXPECT().
		GetTypeProductByID(ctx, req.TypeProductID).
		Return(&entity.TypeProduct{Id: 1, Name: "Kategori"}, nil)

	mock.EXPECT().
		SaveProduct(ctx, gomock.Any()).
		DoAndReturn(func(_ context.Context, p *entity.Product) error {
			p.Id = 99
			return nil
		})

		//resss
	res, err := uc.Execute(ctx, req)
	assert.NoError(t, err)
	assert.Equal(t, int64(99), res.ID)
	assert.Equal(t, "Produk Test", res.Name)
}

func TestExecute_TypeProductNotFound(t *testing.T) {
	mock, uc := setup(t)
	ctx := context.Background()

	req := productdatacreate.InportRequest{}
	req.TypeProductID = 99

	mock.EXPECT().
		GetTypeProductByID(ctx, req.TypeProductID).
		Return(nil, errors.New("not found"))

	// res
	res, err := uc.Execute(ctx, req)
	assert.Nil(t, res)
	assert.ErrorIs(t, err, domerror.ErrTypeProdukNotFound)
}

func TestExecute_SaveProductFailed(t *testing.T) {
	mock, uc := setup(t)
	ctx := context.Background()

	req := productdatacreate.InportRequest{}
	req.SKU = "SKU-001"
	req.Name = "Produk Test"
	req.TypeProductID = 1
	req.Description = "Deskripsi produk"
	req.Unit = "pcs"
	req.Stock = 10
	req.Price = 50000

	// expected
	mock.EXPECT().
		GetTypeProductByID(ctx, req.TypeProductID).
		Return(&entity.TypeProduct{Id: 1}, nil)

	mock.EXPECT().
		SaveProduct(ctx, gomock.Any()).
		Return(errors.New("db error"))

	// res
	res, err := uc.Execute(ctx, req)
	assert.Nil(t, res)
	assert.Error(t, err)
}
