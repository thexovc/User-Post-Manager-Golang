package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/thexovc/gojsoncrud/controllers"
)

func SetupRoutes(router *gin.Engine) {
	auth := router.Group("/auth")
	{
		auth.POST("/register", controllers.Register)
		auth.POST("/login", controllers.Login)
	}

	users := router.Group("/users")
	{
		users.GET("/", controllers.GetUsersAll)
		users.GET("/:id", controllers.GetUserById)
	}
}
