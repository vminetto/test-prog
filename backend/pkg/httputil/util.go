package httputil

import (
	"net/http"
	"recruitment-api/pkg/response"
	"strconv"

	"github.com/gin-gonic/gin"
)

func ParseID(c *gin.Context, param string) (uint, error) {
	id, err := strconv.ParseUint(c.Param(param), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid id")
		return 0, err
	}
	return uint(id), nil
}

func CallerID(c *gin.Context) uint {
	return c.MustGet("userID").(uint)
}
