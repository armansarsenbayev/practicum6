package handlers

import (
	"bookstore/config"
	"bookstore/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func AddFavorite(c *gin.Context) {
	userID, _ := c.Get("user_id")
	bookID, _ := strconv.Atoi(c.Param("id"))

	fav := models.FavoriteBook{
		UserID: userID.(uint),
		BookID: uint(bookID),
	}

	if err := config.DB.FirstOrCreate(&fav, fav).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Added to favorites"})
}

func RemoveFavorite(c *gin.Context) {
	userID, _ := c.Get("user_id")
	bookID, _ := strconv.Atoi(c.Param("id"))

	config.DB.Where("user_id = ? AND book_id = ?", userID, bookID).Delete(&models.FavoriteBook{})
	c.JSON(http.StatusOK, gin.H{"message": "Removed from favorites"})
}

func GetFavorites(c *gin.Context) {
	userID, _ := c.Get("user_id")

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "5"))
	offset := (page - 1) * limit

	var books []models.Book

	config.DB.Joins("JOIN favorite_books ON favorite_books.book_id = books.id").
		Where("favorite_books.user_id = ?", userID).
		Limit(limit).
		Offset(offset).
		Find(&books)

	c.JSON(http.StatusOK, books)
}
