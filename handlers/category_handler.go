package handlers

import (
	"github.com/gin-gonic/gin"
	"practicum6API/models"
)

var Categories = []models.Category{}
var CategoryID = 1

func GetCategories(c *gin.Context) {
	c.JSON(200, Categories)
}

func CreateCategory(c *gin.Context) {
	var category models.Category

	if err := c.ShouldBindJSON(&category); err != nil || category.Name == "" {
		c.JSON(400, gin.H{"error": "Name required"})
		return
	}

	category.ID = CategoryID
	CategoryID++

	Categories = append(Categories, category)

	c.JSON(201, category)
}
