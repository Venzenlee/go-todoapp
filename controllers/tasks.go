package controllers

import "github.com/gin-gonic/gin"a

func GetTask(c *gin.Context) {
	c.JSON(200, gin.H{"message": "tasks fetched"})
}