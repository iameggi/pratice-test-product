package handler

import (
	"errors"
	"pratice-test/domain/domerror"
	"pratice-test/helpers"
	"pratice-test/usecase/productrecommendation"
	"strconv"

	"github.com/gin-gonic/gin"
)

func (h *Router) getProductRecommendationsHandler(inputPort productrecommendation.Inport) gin.HandlerFunc {
	return func(c *gin.Context) {
		idParam := c.Param("id")
		id, err := strconv.ParseInt(idParam, 10, 64)
		if err != nil || id <= 0 {
			helpers.ResponseBadRequest(c, "Format ID produk pada URL tidak valid")
			return
		}

		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "5"))

		res, err := inputPort.Execute(c.Request.Context(), productrecommendation.InportRequest{
			ProductID: id,
			Limit:     limit,
		})
		if err != nil {
			if errors.Is(err, domerror.ErrProductNotFound) {
				helpers.ResponseNotFound(c, domerror.ErrProductNotFound.Error())
				return
			}
			helpers.ResponseInternalError(c, "Gagal mengambil rekomendasi produk")
			return
		}

		helpers.ResponseOKWithMessage(c, "Success", res)
	}
}
