package utils

import (
	"github.com/gin-gonic/gin"
)

func BindJSON[T any](c *gin.Context) (*T, bool) {
	var req T
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{
			"error":   "Invalid input",
			"details": err.Error(),
		})
		return nil, false
	}
	return &req, true
}
