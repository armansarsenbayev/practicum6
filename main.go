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
	router.POST("/authors", handlers.CreateAuthor)
	router.DELETE("/authors/:id", handlers.DeleteAuthor)

	router.GET("/categories", handlers.GetCategories)
	router.POST("/categories", handlers.CreateCategory)

	router.GET("/books", handlers.GetBooks)
	router.GET("/books/:id", handlers.GetBookByID)
	router.POST("/books", handlers.CreateBook)
	router.PUT("/books/:id", handlers.UpdateBook)
	router.DELETE("/books/:id", handlers.DeleteBook)

	router.GET("/books/favorites", handlers.AuthMiddleware(), handlers.GetFavorites)
	router.PUT("/books/:id/favorites", handlers.AuthMiddleware(), handlers.AddFavorite)
	router.DELETE("/books/:id/favorites", handlers.AuthMiddleware(), handlers.RemoveFavorite)

	router.Run(":8080")
}
