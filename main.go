package main

import (
	"fmt"
	"todoapp/database"
	"todoapp/models"
	"todoapp/routes"
)

func main() {
	fmt.Println("hello, Go")
	database.Connect()
	database.DB.AutoMigrate(&models.User{}, &models.Task{})
	fmt.Println("connected to db")
	r := routes.SetupRoutes()
	r.Run()
}
