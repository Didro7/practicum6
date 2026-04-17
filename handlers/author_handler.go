package handlers

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"practicum6API/database"
	"practicum6API/models"
)

func GetAuthors(c *gin.Context) {
	rows, err := database.DB.Query("SELECT id, name FROM authors")
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to fetch authors"})
		return
	}
	defer rows.Close()

	authors := []models.Author{}

	for rows.Next() {
		var a models.Author
		rows.Scan(&a.ID, &a.Name)
		authors = append(authors, a)
	}

	c.JSON(http.StatusOK, authors)
}

func CreateAuthor(c *gin.Context) {
	var author models.Author

	if err := c.ShouldBindJSON(&author); err != nil || author.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Name required"})
		return
	}

	_, err := database.DB.Exec(
		"INSERT INTO authors(name) VALUES($1)",
		author.Name,
	)

	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to create author"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Author created"})
}
