package handler

import (
	"errors"
	"pratice-test/domain/domerror"
	"pratice-test/domain/request"
	"pratice-test/helpers"
	"pratice-test/pkg/logger"
	"pratice-test/usecase/typeproductdatacreate"
	"pratice-test/usecase/typeproductdatadelete"
	"pratice-test/usecase/typeproductdataread"
	"pratice-test/usecase/typeproductdatareadone"
	"pratice-test/usecase/typeproductdataupdate"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

func (h *Router) createTypeProductHandler(inputPort typeproductdatacreate.Inport) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req request.CreateTypeProductRequest
		if !helpers.BindAndValidate(c, &req) {
			return
		}

		res, err := inputPort.Execute(c.Request.Context(), typeproductdatacreate.InportRequest{
			CreateTypeProductRequest: req,
		})
		if err != nil {
			helpers.ResponseInternalError(c, "Gagal insert tipe produk")
			return
		}

		helpers.ResponseCreated(c, res)
	}
}

func (h *Router) getAllTypeProductsHandler(inputPort typeproductdataread.Inport) gin.HandlerFunc {
	return func(c *gin.Context) {
		page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
		name := c.Query("name")

		req := typeproductdataread.InportRequest{
			Page:         page,
			Limit:        limit,
			FilterByName: name,
		}

		res, err := inputPort.Execute(c.Request.Context(), req)
		if err != nil {
			helpers.ResponseInternalError(c, "Gagal mengambil data produk")
			return
		}

		helpers.ResponseOKWithMessage(c, "Success", res)
	}
}

func (h *Router) getOneTypeProductHandler(inputPort typeproductdatareadone.Inport) gin.HandlerFunc {
	return func(c *gin.Context) {
		logger.Info(c.Request.Context(), "called Handler >> read one type product")

		idParam := c.Param("id")
		id, err := strconv.ParseInt(idParam, 10, 64)
		if err != nil {
			helpers.ResponseBadRequest(c, "Format ID tipe produk pada URL tidak valid")
			return
		}

		if id <= 0 {
			helpers.ResponseBadRequest(c, "Format ID tipe produk pada URL tidak valid")
			return
		}

		res, err := inputPort.Execute(c.Request.Context(), typeproductdatareadone.InportRequest{ID: id})
		if err != nil {
			if errors.Is(err, domerror.ErrTypeProdukNotFound) {
				helpers.ResponseNotFound(c, domerror.ErrTypeProdukNotFound.Error())
				return
			}
			helpers.ResponseInternalError(c, "Gagal mengambil data tipe produk")
			return
		}

		helpers.ResponseOKWithMessage(c, "Success", res)
	}
}

func (h *Router) updateTypeProductHandler(inputPort typeproductdataupdate.Inport) gin.HandlerFunc {
	return func(c *gin.Context) {
		logger.Info(c.Request.Context(), "called Handler >> update type product")

		idParam := c.Param("id")
		id, err := strconv.ParseInt(idParam, 10, 64)
		if err != nil {
			helpers.ResponseBadRequest(c, "Format ID tipe produk pada URL tidak valid")
			return
		}

		if id <= 0 {
			helpers.ResponseBadRequest(c, "Format ID tipe produk pada URL tidak valid")
			return
		}

		var req request.UpdateTypeProductRequest
		if !helpers.BindAndValidate(c, &req) {
			return
		}

		res, err := inputPort.Execute(c.Request.Context(), typeproductdataupdate.InportRequest{
			ID:                       id,
			UpdateTypeProductRequest: req,
		})
		if err != nil {
			if errors.Is(err, domerror.ErrTypeProdukNotFound) {
				helpers.ResponseNotFound(c, domerror.ErrTypeProdukNotFound.Error())
				return
			}
			helpers.ResponseInternalError(c, domerror.ErrTypeProdukUpdateFailed.Error())
			return
		}

		helpers.ResponseOKWithMessage(c, "success", res)
	}
}

func (h *Router) deleteTypeProductHandler(inputPort typeproductdatadelete.Inport) gin.HandlerFunc {
	return func(c *gin.Context) {
		logger.Info(c.Request.Context(), "called Handler >> delete type product")

		idParam := c.Param("id")
		id, err := strconv.ParseInt(idParam, 10, 64)
		if err != nil {
			helpers.ResponseBadRequest(c, "Format ID tipe type produk pada URL tidak valid")
			return
		}

		if id <= 0 {
			helpers.ResponseBadRequest(c, "Format ID tipe type produk pada URL tidak valid")
			return
		}

		req := typeproductdatadelete.InportRequest{ID: id}

		res, err := inputPort.Execute(c.Request.Context(), req)
		if err != nil {
			if strings.Contains(err.Error(), "tidak ditemukan") {
				helpers.ResponseNotFound(c, domerror.ErrTypeProdukNotFound.Error())
				return
			}
			helpers.ResponseInternalError(c, domerror.ErrTypeProdukDeleteFailed.Error())
			return
		}

		helpers.ResponseOKWithMessage(c, "Success", res)
	}
}
