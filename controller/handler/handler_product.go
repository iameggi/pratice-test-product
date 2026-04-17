package handler

import (
	"errors"
	"pratice-test/domain/domerror"
	"pratice-test/domain/request"
	"pratice-test/helpers"
	"pratice-test/pkg/logger"
	"pratice-test/usecase/productdatacreate"
	"pratice-test/usecase/productdatadelete"
	"pratice-test/usecase/productdataread"
	"pratice-test/usecase/productdatareadone"
	"pratice-test/usecase/productdataupdate"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

func (h *Router) createProductHandler(inputPort productdatacreate.Inport) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req request.CreateProductRequest
		if !helpers.BindAndValidate(c, &req) {
			return
		}

		res, err := inputPort.Execute(c.Request.Context(), productdatacreate.InportRequest{
			CreateProductRequest: req,
		})
		if err != nil {
			helpers.ResponseInternalError(c, "gagal insert produk")
			return
		}

		helpers.ResponseCreated(c, res)
	}
}

func (h *Router) getOneProductHandler(inputPort productdatareadone.Inport) gin.HandlerFunc {
	return func(c *gin.Context) {
		logger.Info(c.Request.Context(), "called Handler >> read one product")

		idParam := c.Param("id")
		id, err := strconv.ParseInt(idParam, 10, 64)
		if err != nil {
			helpers.ResponseBadRequest(c, "Format ID produk pada URL tidak valid")
			return
		}

		if id <= 0 {
			helpers.ResponseBadRequest(c, "Format ID produk pada URL tidak valid")
			return
		}

		res, err := inputPort.Execute(c.Request.Context(), productdatareadone.InportRequest{ID: id})
		if err != nil {
			if errors.Is(err, domerror.ErrProductNotFound) {
				helpers.ResponseNotFound(c, domerror.ErrProductNotFound.Error())
				return
			}
			helpers.ResponseInternalError(c, "Gagal mengambil data produk")
			return
		}

		helpers.ResponseOKWithMessage(c, "Success", res)
	}
}

func (h *Router) getAllProductsHandler(inputPort productdataread.Inport) gin.HandlerFunc {
	return func(c *gin.Context) {
		page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
		name := c.Query("name")
		typeID := c.Query("type_id")

		sortBy := c.DefaultQuery("sort_by", "date")
		sortOrder := c.DefaultQuery("sort_order", "desc")

		req := productdataread.InportRequest{
			Page:          page,
			Limit:         limit,
			FilterByName:  name,
			SortBy:        sortBy,
			SortOrder:     sortOrder,
			TypeProductID: typeID,
		}

		res, err := inputPort.Execute(c.Request.Context(), req)
		if err != nil {
			helpers.ResponseInternalError(c, "Gagal mengambil data produk")
			return
		}

		helpers.ResponseOKWithMessage(c, "Success", res)
	}
}

func (h *Router) updateProductHandler(inputPort productdataupdate.Inport) gin.HandlerFunc {
	return func(c *gin.Context) {
		logger.Info(c.Request.Context(), "called Handler >> update product")

		idParam := c.Param("id")
		id, err := strconv.ParseInt(idParam, 10, 64)
		if err != nil {
			helpers.ResponseBadRequest(c, "Format ID produk pada URL tidak valid")
			return
		}

		if id <= 0 {
			helpers.ResponseBadRequest(c, "Format ID produk pada URL tidak valid")
			return
		}

		var req request.UpdateProductRequest
		if !helpers.BindAndValidate(c, &req) {
			return
		}

		res, err := inputPort.Execute(c.Request.Context(), productdataupdate.InportRequest{
			ID:                   id,
			UpdateProductRequest: req,
		})
		if err != nil {
			if errors.Is(err, domerror.ErrProductNotFound) {
				helpers.ResponseNotFound(c, domerror.ErrProductNotFound.Error())
				return
			}
			helpers.ResponseInternalError(c, domerror.ErrProductUpdateFailed.Error())
			return
		}

		helpers.ResponseOKWithMessage(c, "success", res)
	}
}

func (h *Router) deleteProductHandler(inputPort productdatadelete.Inport) gin.HandlerFunc {
	return func(c *gin.Context) {
		logger.Info(c.Request.Context(), "called Handler >> delete product")

		idParam := c.Param("id")
		id, err := strconv.ParseInt(idParam, 10, 64)
		if err != nil {
			helpers.ResponseBadRequest(c, "Format ID produk pada URL tidak valid")
			return
		}

		if id <= 0 {
			helpers.ResponseBadRequest(c, "Format ID produk pada URL tidak valid")
			return
		}

		req := productdatadelete.InportRequest{ID: id}

		res, err := inputPort.Execute(c.Request.Context(), req)
		if err != nil {
			if strings.Contains(err.Error(), "tidak ditemukan") {
				helpers.ResponseNotFound(c, domerror.ErrProductNotFound.Error())
				return
			}
			helpers.ResponseInternalError(c, domerror.ErrProductDeleteFailed.Error())
			return
		}

		helpers.ResponseOKWithMessage(c, "Success", res)
	}
}
