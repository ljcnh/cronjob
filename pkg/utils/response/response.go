package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func JSONWithOK(c *gin.Context, data interface{}, errs ...error) {
	if len(errs) > 0 && errs[0] != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    101,
			"message": "failed",
			"error":   errs[0].Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data":    data,
	})
}

func JSONWithFailed(c *gin.Context, code int, data interface{}, errs ...error) {
	if len(errs) > 0 && errs[0] != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    code,
			"message": "failed",
			"error":   errs[0].Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code":    code,
		"message": "failed",
		"data":    data,
	})
}
