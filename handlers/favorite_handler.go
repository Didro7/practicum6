package handlers

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"practicum6API/database"
	"practicum6API/models"
	"strconv"
)

func AddFavorite(c *gin.Context) {
	userID := c.GetInt("user_id")
	bookID, _ := strconv.Atoi(c.Param("bookId"))

	_, err := database.DB.Exec(`
		INSERT INTO favorite_books(user_id, book_id)
		VALUES($1, $2)
		ON CONFLICT DO NOTHING
	`, userID, bookID)

	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to add favorite"})
		return
	}

	c.JSON(200, gin.H{"message": "Added to favorites"})
}

func RemoveFavorite(c *gin.Context) {
	userID := c.GetInt("user_id")
	bookID, _ := strconv.Atoi(c.Param("bookId"))

	_, err := database.DB.Exec(`
		DELETE FROM favorite_books
		WHERE user_id = $1 AND book_id = $2
	`, userID, bookID)

	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to remove favorite"})
		return
	}

	c.JSON(200, gin.H{"message": "Removed from favorites"})
}

func GetFavorites(c *gin.Context) {
	userID := c.GetInt("user_id")

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "5"))

	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 5
	}

	offset := (page - 1) * limit

	rows, err := database.DB.Query(`
		SELECT b.id, b.title, b.author_id, b.category_id, b.price
		FROM books b
		JOIN favorite_books f ON b.id = f.book_id
		WHERE f.user_id = $1
		ORDER BY f.created_at DESC
		LIMIT $2 OFFSET $3
	`, userID, limit, offset)

	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to fetch favorites"})
		return
	}
	defer rows.Close()

	favorites := []models.Book{}

	for rows.Next() {
		var b models.Book
		rows.Scan(&b.ID, &b.Title, &b.AuthorID, &b.CategoryID, &b.Price)
		favorites = append(favorites, b)
	}

	c.JSON(http.StatusOK, favorites)
}
