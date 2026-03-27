package handlers

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"practicum6API/models"
)

var categories = []models.Category{}
var categoryID = 1

func GetCategories(c *gin.Context) {
	c.JSON(http.StatusOK, categories)
}

func CreateCategory(c *gin.Context) {
	var category models.Category

	if err := c.ShouldBindJSON(&category); err != nil || category.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Name required"})
		return
	}

	category.ID = categoryID
	categoryID++

	categories = append(categories, category)

	c.JSON(http.StatusCreated, category)
}
