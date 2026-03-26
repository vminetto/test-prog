package response

import (
	"errors"
	"net/http"
	"recruitment-api/pkg/apperr"

	"github.com/gin-gonic/gin"
)

type envelope struct {
	Success bool   `json:"success"`
	Data    any    `json:"data,omitempty"`
	Error   string `json:"error,omitempty"`
}

type paginatedEnvelope struct {
	Success bool `json:"success"`
	Data    any  `json:"data"`
	Meta    Meta `json:"meta"`
}

type Meta struct {
	Total    int64 `json:"total"`
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
}

func Success(c *gin.Context, status int, data any) {
	c.JSON(status, envelope{Success: true, Data: data})
}

func Paginated(c *gin.Context, status int, data any, total int64, page, pageSize int) {
	c.JSON(status, paginatedEnvelope{
		Success: true,
		Data:    data,
		Meta:    Meta{Total: total, Page: page, PageSize: pageSize},
	})
}

func Error(c *gin.Context, status int, msg string) {
	c.JSON(status, envelope{Success: false, Error: msg})
}

func Err(c *gin.Context, err error) {
	switch {
	case errors.Is(err, apperr.ErrNotFound):
		Error(c, http.StatusNotFound, err.Error())
	case errors.Is(err, apperr.ErrForbidden):
		Error(c, http.StatusForbidden, err.Error())
	case errors.Is(err, apperr.ErrConflict):
		Error(c, http.StatusConflict, err.Error())
	case errors.Is(err, apperr.ErrBadRequest):
		Error(c, http.StatusBadRequest, err.Error())
	default:
		Error(c, http.StatusInternalServerError, "internal server error")
	}
}
