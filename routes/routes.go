package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/thexovc/gojsoncrud/controllers"
	"github.com/thexovc/gojsoncrud/middlewares"
)

func SetupRoutes(router *gin.Engine) {
	auth := router.Group("/auth")
	{
		auth.POST("/register", controllers.Register)
		auth.POST("/login", controllers.Login)
	}

	protected := router.Group("/users")
	protected.Use(middlewares.AuthMiddleware())
	{
		protected.GET("/", controllers.GetUsersAll)
		protected.GET("/:id", controllers.GetUserById)
	}
}
