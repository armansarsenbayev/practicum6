package handlers

import (
	"bookstore/config"
	"bookstore/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetBooks(c *gin.Context) {
	pageStr := c.DefaultQuery("page", "1")
	limitStr := c.DefaultQuery("limit", "10")
	categoryIdStr := c.Query("categoryId")

	page, _ := strconv.Atoi(pageStr)
	limit, _ := strconv.Atoi(limitStr)
	offset := (page - 1) * limit

	var books []models.Book
	query := config.DB.Model(&models.Book{})

	if categoryIdStr != "" {
		categoryId, _ := strconv.Atoi(categoryIdStr)
		query = query.Where("category_id = ?", categoryId)
	}

	query.Limit(limit).Offset(offset).Find(&books)

	c.JSON(http.StatusOK, books)
}

func GetBookByID(c *gin.Context) {
	var book models.Book
	if err := config.DB.First(&book, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Book not found"})
		return
	}
	c.JSON(http.StatusOK, book)
}

func CreateBook(c *gin.Context) {
	var book models.Book
	c.ShouldBindJSON(&book)
	config.DB.Create(&book)
	c.JSON(http.StatusOK, book)
}

func UpdateBook(c *gin.Context) {
	var book models.Book
	if err := config.DB.First(&book, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Book not found"})
		return
	}
	c.ShouldBindJSON(&book)
	config.DB.Save(&book)
	c.JSON(http.StatusOK, book)
}

func DeleteBook(c *gin.Context) {
	config.DB.Delete(&models.Book{}, c.Param("id"))
	c.JSON(http.StatusOK, gin.H{"message": "Book deleted"})
}
