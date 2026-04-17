package handlers

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"practicum6API/database"
	"practicum6API/models"
	"strconv"
)

func GetBooks(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "5"))

	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 5
	}

	offset := (page - 1) * limit

	rows, err := database.DB.Query(
		"SELECT id, title, author_id, category_id, price FROM books LIMIT $1 OFFSET $2",
		limit, offset,
	)
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to fetch books"})
		return
	}
	defer rows.Close()

	books := []models.Book{}

	for rows.Next() {
		var b models.Book
		rows.Scan(&b.ID, &b.Title, &b.AuthorID, &b.CategoryID, &b.Price)
		books = append(books, b)
	}

	c.JSON(http.StatusOK, books)
}

func CreateBook(c *gin.Context) {
	var book models.Book

	if err := c.ShouldBindJSON(&book); err != nil {
		c.JSON(400, gin.H{"error": "Invalid data"})
		return
	}

	if book.Title == "" || book.Price <= 0 {
		c.JSON(400, gin.H{"error": "Title required and price must be > 0"})
		return
	}

	_, err := database.DB.Exec(
		"INSERT INTO books(title, author_id, category_id, price) VALUES($1, $2, $3, $4)",
		book.Title, book.AuthorID, book.CategoryID, book.Price,
	)

	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to create book"})
		return
	}

	c.JSON(201, gin.H{"message": "Book created"})
}
