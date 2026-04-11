package main

import (
	"bookstore/config"
	"bookstore/handlers"
	"bookstore/models"

	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDB()

	config.DB.AutoMigrate(
		&models.User{},
		&models.Author{},
		&models.Category{},
		&models.Book{},
		&models.FavoriteBook{},
	)

	router := gin.Default()

	router.POST("/register", handlers.Register)
	router.POST("/login", handlers.Login)

	router.GET("/authors", handlers.GetAuthors)
	router.GET("/categories", handlers.GetCategories)
	router.GET("/books", handlers.GetBooks)
	router.GET("/books/:id", handlers.GetBookByID)

	protected := router.Group("/")
	protected.Use(handlers.AuthMiddleware())
	{
		protected.POST("/authors", handlers.CreateAuthor)
		protected.DELETE("/authors/:id", handlers.DeleteAuthor)
		protected.POST("/categories", handlers.CreateCategory)
		protected.POST("/books", handlers.CreateBook)
		protected.PUT("/books/:id", handlers.UpdateBook)
		protected.DELETE("/books/:id", handlers.DeleteBook)

		protected.GET("/books/favorites", handlers.GetFavorites)
		protected.PUT("/books/:id/favorites", handlers.AddFavorite)
		protected.DELETE("/books/:id/favorites", handlers.RemoveFavorite)
	}

	router.Run(":8080")
}
