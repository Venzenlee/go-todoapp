package controllers
 
import (
	"net/http"
	"github.com/gin-gonic/gin"
	"todoapp/models"
	"todoapp/database"
	"golang.org/x/crypto/bcrypt"
)

func Login(c *gin.Context) {
	var input models.LoginInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error":err.Error()})
		return // STRUCT ONLY 
	}
 //GET USER FROM DB
 var user models.User
 if err := database.DB.Where("email = ?", input.Email).First(&user).Error; err != nil {c.JSON(http.StatusUnauthorized, gin.H{"error": " no val email"})
 return 
}
	//password check in
	
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no val pass"})
		return
	}
	//generate jwt 
	tokenString, err := GenerateJWT(user.UserID, user.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"message": "login sucs",
		"token": tokenString,
        "username": user.Username,
        "email": user.Email,
})
}