package helpers

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type APIResponse struct {
	Status  int    `json:"status"`
	Message string `json:"message,omitempty"`
	Data    any    `json:"data,omitempty"`
	Errors  any    `json:"errors,omitempty"`
}

func BindAndValidate(c *gin.Context, req any) bool {
	if err := c.ShouldBindJSON(req); err != nil {
		c.JSON(http.StatusBadRequest, APIResponse{
			Status:  http.StatusBadRequest,
			Message: "Format payload tidak valid",
			Errors:  err.Error(),
		})
		return false
	}

	v := GetValidator()
	if err := v.Struct(req); err != nil {
		c.JSON(http.StatusBadRequest, APIResponse{
			Status:  http.StatusBadRequest,
			Message: "Validasi gagal",
			Errors:  formatValidationErrors(err),
		})
		return false
	}

	return true
}

func formatValidationErrors(err error) map[string]string {
	errs := make(map[string]string)

	var ve validator.ValidationErrors
	if ok := errors.As(err, &ve); !ok {
		errs["general"] = err.Error()
		return errs
	}

	for _, fe := range ve {
		field := strings.ToLower(fe.Field())
		errs[field] = humanizeValidationError(fe)
	}
	return errs
}

func humanizeValidationError(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return fmt.Sprintf("%s wajib diisi", fe.Field())
	case "min":
		return fmt.Sprintf("%s minimal %s karakter", fe.Field(), fe.Param())
	case "max":
		return fmt.Sprintf("%s maksimal %s karakter", fe.Field(), fe.Param())
	case "len":
		return fmt.Sprintf("%s harus tepat %s karakter", fe.Field(), fe.Param())
	case "numeric":
		return fmt.Sprintf("%s harus berupa angka", fe.Field())
	case "alpha":
		return fmt.Sprintf("%s hanya boleh huruf", fe.Field())
	case "email":
		return fmt.Sprintf("%s format email tidak valid", fe.Field())
	case "oneof":
		return fmt.Sprintf("%s harus salah satu dari: %s", fe.Field(), fe.Param())
	case "datetime":
		return fmt.Sprintf("%s format tanggal tidak valid (gunakan: %s)", fe.Field(), fe.Param())
	default:
		return fmt.Sprintf("%s tidak valid", fe.Field())
	}
}

func ResponseOK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, APIResponse{
		Status: http.StatusOK,
		Data:   data,
	})
}

func ResponseCreated(c *gin.Context, data any) {
	c.JSON(http.StatusCreated, APIResponse{
		Status: http.StatusCreated,
		Data:   data,
	})
}

func ResponseCreatedWithMessage(c *gin.Context, message string, data any) {
	c.JSON(http.StatusCreated, APIResponse{
		Status:  http.StatusCreated,
		Message: message,
		Data:    data,
	})
}

func ResponseOKWithMessage(c *gin.Context, message string, data any) {
	c.JSON(http.StatusOK, APIResponse{
		Status:  http.StatusOK,
		Message: message,
		Data:    data,
	})
}

func ResponseNotFound(c *gin.Context, message string) {
	c.JSON(http.StatusNotFound, APIResponse{
		Status:  http.StatusNotFound,
		Message: message,
	})
}

func ResponseInternalError(c *gin.Context, message string) {
	c.JSON(http.StatusInternalServerError, APIResponse{
		Status:  http.StatusInternalServerError,
		Message: message,
	})
}

func ResponseBadRequest(c *gin.Context, message string) {
	c.JSON(http.StatusBadRequest, APIResponse{
		Status:  http.StatusBadRequest,
		Message: message,
	})
}
