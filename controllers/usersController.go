package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/thexovc/gojsoncrud/initializers"
	"github.com/thexovc/gojsoncrud/models"
)

func GetUsersAll(c *gin.Context) {
	var users []models.User
	initializers.DB.Find(&users)

	c.JSON(http.StatusOK, gin.H{"users": users})

}

func GetUserById(c *gin.Context) {
	id := c.Param("id")

	var user models.User
	initializers.DB.First(&user, id)

	c.JSON(http.StatusOK, gin.H{"user": user})
}

func GetMe(c *gin.Context) {
	user, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "User not found in context"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"user": user.(models.User)})
}
