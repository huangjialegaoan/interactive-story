package httputil

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "ok",
		Data:    data,
	})
}

func Error(c *gin.Context, httpCode int, msg string) {
	c.JSON(httpCode, Response{
		Code:    httpCode,
		Message: msg,
	})
}

func Paginated(c *gin.Context, data interface{}, total int, page, pageSize int) {
	c.JSON(http.StatusOK, gin.H{
		"code":     0,
		"message":  "ok",
		"data":     data,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	})
}
