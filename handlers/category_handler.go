package handlers

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"practicum6API/database"
	"practicum6API/models"
)

func GetCategories(c *gin.Context) {
	rows, err := database.DB.Query("SELECT id, name FROM categories")
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to fetch categories"})
		return
	}
	defer rows.Close()

	categories := []models.Category{}

	for rows.Next() {
		var cat models.Category
		rows.Scan(&cat.ID, &cat.Name)
		categories = append(categories, cat)
	}

	c.JSON(http.StatusOK, categories)
}

func CreateCategory(c *gin.Context) {
	var category models.Category

	if err := c.ShouldBindJSON(&category); err != nil || category.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Name required"})
		return
	}

	_, err := database.DB.Exec(
		"INSERT INTO categories(name) VALUES($1)",
		category.Name,
	)

	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to create category"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Category created"})
}
