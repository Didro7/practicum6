package main

import (
	"github.com/gin-gonic/gin"
	"practicum6API/database"
	"practicum6API/handlers"
	"practicum6API/middleware"
)

func main() {
	database.Connect()

	r := gin.Default()

	r.POST("/register", handlers.Register)
	r.POST("/login", handlers.Login)

	r.GET("/authors", handlers.GetAuthors)
	r.POST("/authors", handlers.CreateAuthor)

	r.GET("/categories", handlers.GetCategories)
	r.POST("/categories", handlers.CreateCategory)

	r.GET("/books", handlers.GetBooks)
	r.POST("/books", handlers.CreateBook)

	auth := r.Group("/")
	auth.Use(middleware.AuthMiddleware())

	auth.GET("/books/favorites", handlers.GetFavorites)
	auth.PUT("/books/:bookId/favorites", handlers.AddFavorite)
	auth.DELETE("/books/:bookId/favorites", handlers.RemoveFavorite)

	r.Run(":8080")
}
