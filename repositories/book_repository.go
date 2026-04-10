package repositories

import (
	"rplibrary/config"
	"rplibrary/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func CreateBook(book *models.Book) error {
	return config.DB.Create(book).Error
}

func FindAllBooks() ([]models.Book, error) {
	var books []models.Book
	err := config.DB.Preload("Tags").Find(&books).Error
	return books, err
}

func FindBookByID(id string) (*models.Book, error) {
	var book models.Book
	err := config.DB.Preload("Tags").Where("id = ?", id).First(&book).Error

	if err != nil {
		return nil, err
	}

	return &book, err
}

func UpdateBook(book *models.Book) error {
	return config.DB.Save(book).Error
}

func DeleteBook(id string) error {
	return config.DB.Where("id = ?", id).Delete(&models.Book{}).Error
}

func IsBookExists(id uuid.UUID) bool {
	var count int64
	config.DB.Model(&models.Book{}).Where("id = ?", id).Count(&count)
	return count > 0
}

func DecrementStock(id string) error {
	return config.DB.Model(&models.Book{}).Where("id = ? AND stock > 0", id).UpdateColumn("stock", gorm.Expr("stock - 1")).Error
}

func IncrementStock(id string) error {
	return config.DB.Model(&models.Book{}).Where("id = ?", id).UpdateColumn("stock", gorm.Expr("stock + 1")).Error
}
