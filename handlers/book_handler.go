package handlers

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"practicum6API/models"
	"strconv"
)

var books = []models.Book{}
var bookID = 1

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
	for _, b := range books {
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
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON"})
		return
	}

	if book.Title == "" || book.Price <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Title and valid price required"})
		return
	}

	book.ID = bookID
	bookID++

	books = append(books, book)

	c.JSON(http.StatusCreated, book)
}
func GetBookByID(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	for _, b := range books {
		if b.ID == id {
			c.JSON(http.StatusOK, b)
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "Book not found"})
}
func UpdateBook(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var updated models.Book
	c.ShouldBindJSON(&updated)

	for i, b := range books {
		if b.ID == id {
			if updated.Title != "" {
				b.Title = updated.Title
			}
			if updated.Price > 0 {
				b.Price = updated.Price
			}
			b.AuthorID = updated.AuthorID
			b.CategoryID = updated.CategoryID

			books[i] = b
			c.JSON(http.StatusOK, b)
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "Book not found"})
}
func DeleteBook(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	for i, b := range books {
		if b.ID == id {
			books = append(books[:i], books[i+1:]...)
			c.JSON(http.StatusOK, gin.H{"message": "Deleted"})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "Book not found"})
}
