package routes

import (
	"fmt"
	"todoapp/controllers"
	"todoapp/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes() *gin.Engine {
	r := gin.Default()
	fmt.Println("gin working")
	r.POST("/signup", controllers.Signup)
	r.GET("/signup", controllers.Signup)
	r.POST("/login", controllers.Login)

	//middelware authorization 
r.GET("/tt", middleware.Middleware(), controllers.GetTask)
	return r
}
