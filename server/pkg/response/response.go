package response

import "github.com/gin-gonic/gin"

// OK writes a success payload.
func OK(c *gin.Context, payload any) {
	c.JSON(200, gin.H{"data": payload})
}

// Created writes a created response.
func Created(c *gin.Context, payload any) {
	c.JSON(201, gin.H{"data": payload})
}

// Error writes an error message with status code.
func Error(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"error": message})
}
