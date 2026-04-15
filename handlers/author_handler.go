package handlers

import (
	"github.com/gin-gonic/gin"
	"practicum6API/models"
)

var Authors = []models.Author{}
var AuthorID = 1

func GetAuthors(c *gin.Context) {
	c.JSON(200, Authors)
}

func CreateAuthor(c *gin.Context) {
	var author models.Author

	if err := c.ShouldBindJSON(&author); err != nil || author.Name == "" {
		c.JSON(400, gin.H{"error": "Name required"})
		return
	}

	author.ID = AuthorID
	AuthorID++

	Authors = append(Authors, author)

	c.JSON(201, author)
}
