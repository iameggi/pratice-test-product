package handler

import (
	"net/http"
	"pratice-test/usecase/authlogin"
	"pratice-test/usecase/authregistration"

	"github.com/gin-gonic/gin"
)

func (h *Router) authRegistrationHandler(inputPort authregistration.Inport) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req authregistration.InportRequest

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Format payload tidak valid"})
			return
		}

		res, err := inputPort.Execute(c.Request.Context(), req)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, gin.H{
			"status":  http.StatusCreated,
			"message": "Success",
			"data":    res,
		})
	}
}

func (h *Router) authLoginHandler(inputPort authlogin.Inport) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req authlogin.InportRequest

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Format payload tidak valid"})
			return
		}

		res, err := inputPort.Execute(c.Request.Context(), req)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status":  http.StatusOK,
			"message": "Success",
			"data":    res,
		})
	}
}
