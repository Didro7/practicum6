package main

import (
	"github.com/gin-gonic/gin"
	"practicum6API/handlers"
)

func FakeJWT() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("user_id", 1) // fake logged user
		c.Next()
	}
}

func main() {
	r := gin.Default()

	r.GET("/books", handlers.GetBooks)
	r.POST("/books", handlers.CreateBook)
	r.GET("/books/:id", handlers.GetBookByID)
	r.PUT("/books/:id", handlers.UpdateBook)
	r.DELETE("/books/:id", handlers.DeleteBook)

	r.GET("/authors", handlers.GetAuthors)
	r.POST("/authors", handlers.CreateAuthor)

	r.GET("/categories", handlers.GetCategories)
	r.POST("/categories", handlers.CreateCategory)

	auth := r.Group("/")
	auth.Use(FakeJWT())

	auth.GET("/books/favorites", handlers.GetFavorites)
	auth.PUT("/books/:bookId/favorites", handlers.AddFavorite)
	auth.DELETE("/books/:bookId/favorites", handlers.RemoveFavorite)

	r.Run(":8080")
}
