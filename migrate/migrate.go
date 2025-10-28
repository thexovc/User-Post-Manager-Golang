package main

import (
	"github.com/thexovc/gojsoncrud/initializers"
	"github.com/thexovc/gojsoncrud/models"
)

func init() {
	initializers.LoadEnvVariables()
	initializers.ConnectToDB()

}

func main() {
	initializers.DB.AutoMigrate(&models.Post{}, &models.User{})
}
