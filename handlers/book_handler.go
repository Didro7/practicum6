package handlers

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"practicum6API/models"
	"strconv"
)

var Books = []models.Book{}
var BookID = 1

func GetBooks(c *gin.Context) {
	category := c.Query("category_id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "5"))

	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 5
	}

	filtered := []models.Book{}

	for _, b := range Books {
		if category == "" || strconv.Itoa(b.CategoryID) == category {
			filtered = append(filtered, b)
		}
	}

	start := (page - 1) * limit
	end := start + limit

	if start > len(filtered) {
		start = len(filtered)
	}
	if end > len(filtered) {
		end = len(filtered)
	}

	c.JSON(http.StatusOK, filtered[start:end])
}

func CreateBook(c *gin.Context) {
	var book models.Book

	if err := c.ShouldBindJSON(&book); err != nil {
		c.JSON(400, gin.H{"error": "Invalid JSON"})
		return
	}

	if book.Title == "" || book.Price <= 0 {
		c.JSON(400, gin.H{"error": "Title and valid price required"})
		return
	}

	book.ID = BookID
	BookID++

	Books = append(Books, book)

	c.JSON(201, book)
}

func GetBookByID(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	for _, b := range Books {
		if b.ID == id {
			c.JSON(200, b)
			return
		}
	}

	c.JSON(404, gin.H{"error": "Book not found"})
}

func UpdateBook(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var updated models.Book

	if err := c.ShouldBindJSON(&updated); err != nil {
		c.JSON(400, gin.H{"error": "Invalid JSON"})
		return
	}

	for i, b := range Books {
		if b.ID == id {
			updated.ID = id
			Books[i] = updated
			c.JSON(200, updated)
			return
		}
	}

	c.JSON(404, gin.H{"error": "Book not found"})
}

func DeleteBook(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	for i, b := range Books {
		if b.ID == id {
			Books = append(Books[:i], Books[i+1:]...)
			c.JSON(200, gin.H{"message": "Deleted"})
			return
		}
	}

	c.JSON(404, gin.H{"error": "Book not found"})
}
