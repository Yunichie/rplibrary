package handlers

import (
	"net/http"
	"rplibrary/models"
	"rplibrary/repositories"
	"rplibrary/utils"

	"github.com/gin-gonic/gin"
)

type BookRequest struct {
	Title       string `form:"title" binding:"required"`
	Author      string `form:"author" binding:"required"`
	Description string `form:"description"`
	Stock       int    `form:"stock" binding:"required,min=1"`
}

func GetAllBooks(c *gin.Context) {
	books, err := repositories.FindAllBooks()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch books"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": books})
}

func GetBookByID(c *gin.Context) {
	id := c.Param("id")

	book, err := repositories.FindBookByID(id)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Book not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": book})
}

func CreateBook(c *gin.Context) {
	var req BookRequest

	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	book := models.Book{
		Title:       req.Title,
		Author:      req.Author,
		Description: req.Description,
		Stock:       req.Stock,
	}

	file, err := c.FormFile("cover")
	if err == nil {
		if !utils.AllowedImageType(file.Filename) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid image type"})
			return
		}

		savePath, err := utils.SaveUploadedFile(file, "covers")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}

		if err := c.SaveUploadedFile(file, savePath); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		book.Cover = savePath
	}

	if err := repositories.CreateBook(&book); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": book})
}

func UpdateBook(c *gin.Context) {
	id := c.Param("id")

	book, err := repositories.FindBookByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Book not found"})
		return
	}

	var req BookRequest

	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	book.Title = req.Title
	book.Author = req.Author
	book.Description = req.Description
	book.Stock = req.Stock

	file, err := c.FormFile("cover")
	if err == nil {
		if !utils.AllowedImageType(file.Filename) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Only jpg, jpeg, png, webp are allowed"})
			return
		}

		savePath, err := utils.SaveUploadedFile(file, "covers")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process image"})
			return
		}

		if err := c.SaveUploadedFile(file, savePath); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save image"})
			return
		}

		book.Cover = savePath
	}

	if err := repositories.UpdateBook(book); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": book})
}

func DeleteBook(c *gin.Context) {
	id := c.Param("id")

	_, err := repositories.FindBookByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Book not found"})
		return
	}

	if err := repositories.DeleteBook(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Book deleted successfully"})
}
