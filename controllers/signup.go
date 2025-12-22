package controllers

import (
	"todoapp/models"
	"net/http"
	"todoapp/database"
	"golang.org/x/crypto/bcrypt"
	
"github.com/gin-gonic/gin"
)

func Signup(c *gin.Context) {
	var input models.Signup

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return 
	}
	//hassh password 
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash"})
		return
	}
	user := models.User{
		Username: input.Username,
		Email: input.Email,
		Password: string(hashedPassword),
	}
	if err := database.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}



	c.JSON(http.StatusOK, gin.H{"message": "signup sucess"})

	
}
