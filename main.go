package main

import (
	"github.com/gin-gonic/gin"
	"github.com/thexovc/gojsoncrud/controllers"
	"github.com/thexovc/gojsoncrud/initializers"
	"github.com/thexovc/gojsoncrud/routes"
)

func init() {
	initializers.LoadEnvVariables()
	initializers.ConnectToDB()
}

func main() {
	router := gin.Default()
	router.POST("/posts", controllers.PostsCreate)
	router.GET("/posts", controllers.PostIndex)
	router.GET("/posts/:id", controllers.PostShow)
	router.PUT("/posts/:id", controllers.PostUpdate)
	router.DELETE("/posts/:id", controllers.PostDelete)

	routes.SetupRoutes(router)

	router.Run()
}
