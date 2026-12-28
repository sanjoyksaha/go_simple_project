package helpers

import (
	"net/http"

	"github.com/gin-gonic/gin"

)

func ResponseJsonWithErrors(c *gin.Context, httpStatus, status int, message string, errors any) {
	c.JSON(http.StatusBadRequest, gin.H{
		"status":  	status,
		"message": 	message,
		"errors":   errors,
	})
}

func SuccessResponseJson(c *gin.Context, httpStatus, status int, message string) {
	c.JSON(http.StatusOK, gin.H{
		"status":  status,
		"message": message,
	})
}

func SuccessResponseJsonWithData(c *gin.Context, httpStatus, status int, message string, data any) {
	c.JSON(http.StatusOK, gin.H{
		"status":  status,
		"message": message,
		"data":    data,
	})
}