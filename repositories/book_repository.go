package repositories

import (
	"rplibrary/config"
	"rplibrary/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type BookFilter struct {
	Search string
	Author string
	TagID  string
}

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
	return config.DB.Transaction(func(tx *gorm.DB) error {
		book := &models.Book{}
		book.ID = uuid.MustParse(id)
		if err := tx.Model(book).Association("Tags").Clear(); err != nil {
			return err
		}

		return tx.Where("id = ?", id).Delete(&models.Book{}).Error
	})
}

func SearchBooks(filter BookFilter) ([]models.Book, error) {
	var books []models.Book

	query := config.DB.Preload("Tags")

	if filter.Search != "" {
		search := "%" + filter.Search + "%"
		query = query.Where("title ILIKE ? OR description ILIKE ?", search, search)
	}

	if filter.Author != "" {
		query = query.Where("author ILIKE ?", "%"+filter.Author+"%")
	}

	if filter.TagID != "" {
		query = query.
			Joins("JOIN book_tags ON book_tags.book_id = books.id").
			Where("book_tags.tag_id = ?", filter.TagID)
	}

	err := query.Find(&books).Error
	return books, err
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
