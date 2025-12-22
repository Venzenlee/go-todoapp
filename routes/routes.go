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
	api := r.Group("/aa")
	api.Use(middleware.Middleware())
	api.GET("/tt", controllers.GetTasks)
	return r
}
