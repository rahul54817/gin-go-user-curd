package main

import (
	"gin-go-user-curd/config"
	"gin-go-user-curd/routes"

	"github.com/gin-gonic/gin"
)

func main() {

	config.ConnectDb()

	router := gin.Default()

	routes.UserRoutes(router)

	router.Run(":8080")
}
