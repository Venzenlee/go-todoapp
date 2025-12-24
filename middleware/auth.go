package middleware

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"strings"
	"todoapp/controllers"
)

var JwtKey = []byte("my_secret_key")

// get token header(algorith or type) payload((data like user id ,exp) signature (hmac or rsa )
	func Middleware() gin.HandlerFunc {
		return func(c *gin.Context) {
			//define auth header before use 
			authHeader:= c.GetHeader("Authorization")

			if authHeader == "" {c.JSON(http.StatusUnauthorized, gin.H{"error": "missing tok"})
			c.Abort()
			return
		}
//trim prefix 
tokenString := strings.TrimPrefix(authHeader, "Bearer ")
// parse header token 
token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
	return controllers.JwtKey, nil
})

//check the token is valid 
if err != nil || !token.Valid {
	c.JSON(http.StatusUnauthorized, gin.H{"error": "wrong tok"})
	c.Abort()
	return
}
	// check role 
	claims := token.Claims.(jwt.MapClaims)
	c.Set("user_id", claims["user_id"])
	c.Set("role", claims["role"])
	c.Next()
}
}



