package handler

import (
	"pratice-test/domain/request"
	"pratice-test/helpers"
	"pratice-test/pkg/logger"
	"pratice-test/usecase/attendancedatacreate"
	"strings"

	"github.com/gin-gonic/gin"
)

func (h *Router) createAttendanceHandler(inputPort attendancedatacreate.Inport) gin.HandlerFunc {
	return func(c *gin.Context) {
		var reqBody request.CreateAttendanceRequest

		if err := c.ShouldBindJSON(&reqBody); err != nil {
			helpers.ResponseBadRequest(c, "Format data tidak valid")
			return
		}

		clientIP := c.ClientIP()
		userAgent := c.Request.UserAgent()

		req := attendancedatacreate.InportRequest{
			UserId:    reqBody.UserId,
			Latitude:  reqBody.Latitude,
			Longitude: reqBody.Longitude,
			IpAddress: clientIP,
			UserAgent: userAgent,
		}

		res, err := inputPort.Execute(c.Request.Context(), req)
		if err != nil {
			logger.Error(c.Request.Context(), "error from db >>", err)
			if strings.Contains(err.Error(), "terlalu cepat") {
				helpers.ResponseBadRequest(c, err.Error())
				return
			}
			helpers.ResponseInternalError(c, "Gagal melakukan absensi")
			return
		}

		helpers.ResponseCreatedWithMessage(c, "Success", res)
	}
}
