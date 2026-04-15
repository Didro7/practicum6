package handlers

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"practicum6API/models"
	"strconv"
	"time"
)

var Favorites = []models.FavoriteBook{}

func AddFavorite(c *gin.Context) {
	userID := c.GetInt("user_id")
	bookID, _ := strconv.Atoi(c.Param("bookId"))

	for _, f := range Favorites {
		if f.UserID == userID && f.BookID == bookID {
			c.JSON(200, gin.H{"message": "Already favorite"})
			return
		}
	}

	Favorites = append(Favorites, models.FavoriteBook{
		UserID:    userID,
		BookID:    bookID,
		CreatedAt: time.Now(),
	})

	c.JSON(200, gin.H{"message": "Added to favorites"})
}

func RemoveFavorite(c *gin.Context) {
	userID := c.GetInt("user_id")
	bookID, _ := strconv.Atoi(c.Param("bookId"))

	for i, f := range Favorites {
		if f.UserID == userID && f.BookID == bookID {
			Favorites = append(Favorites[:i], Favorites[i+1:]...)
			c.JSON(200, gin.H{"message": "Removed from favorites"})
			return
		}
	}

	c.JSON(404, gin.H{"error": "Favorite not found"})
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

	var result []models.Book

	for _, f := range Favorites {
		if f.UserID == userID {
			for _, b := range Books {
				if b.ID == f.BookID {
					result = append(result, b)
				}
			}
		}
	}

	start := (page - 1) * limit
	end := start + limit

	if start > len(result) {
		start = len(result)
	}
	if end > len(result) {
		end = len(result)
	}

	c.JSON(http.StatusOK, result[start:end])
}
