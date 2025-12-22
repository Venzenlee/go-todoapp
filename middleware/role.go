package middleware

import (
	"net/http"
	"github.com/gin-gonic/gin"
)

func ReqR(reqR string) gin.HandlerFunc {
    return func(c *gin.Context) {
        userRole, exists := c.Get("role")
        if !exists || userRole != reqR {
            c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
            c.Abort()
            return
        }
        c.Next()
    }
}

