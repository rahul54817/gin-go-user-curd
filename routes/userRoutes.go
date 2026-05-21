package routes

import (
	"gin-go-user-curd/controllers"

	"github.com/gin-gonic/gin"
)

func UserRoutes(router *gin.Engine) {
	router.POST("/users", controllers.CreateUser)
	router.GET("/users", controllers.GetUsers)
	router.GET("/users/:id", controllers.GetUserbyId)
	router.DELETE("/users/:id", controllers.DeleteUser)
	router.PUT("/users/:id", controllers.UpdateUser)
}
