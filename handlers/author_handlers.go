package handlers

import (
	"bookstore/config"
	"bookstore/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetAuthors(c *gin.Context) {
	var authors []models.Author
	config.DB.Find(&authors)
	c.JSON(http.StatusOK, authors)
}

func CreateAuthor(c *gin.Context) {
	var author models.Author
	c.ShouldBindJSON(&author)
	config.DB.Create(&author)
	c.JSON(http.StatusOK, author)
}

func DeleteAuthor(c *gin.Context) {
	config.DB.Delete(&models.Author{}, c.Param("id"))
	c.JSON(http.StatusOK, gin.H{"message": "Author deleted"})
}
