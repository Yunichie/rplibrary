package repositories

import (
	"fmt"
	"rplibrary/config"
	"rplibrary/models"
	"time"

	"gorm.io/gorm"
)

func CreateLoan(loan *models.Loan) error {
	return config.DB.Create(loan).Error
}

func FindLoansByUserID(userID string) ([]models.Loan, error) {
	var loans []models.Loan

	err := config.DB.Preload("Book").Where("user_id = ?", userID).Find(&loans).Error
	return loans, err
}

func FindAllLoans() ([]models.Loan, error) {
	var loans []models.Loan

	err := config.DB.Preload("Book").Preload("User").Find(&loans).Error
	return loans, err
}

func FindLoanByID(id string) (*models.Loan, error) {
	var loan models.Loan

	err := config.DB.Preload("Book").Preload("User").Where("id = ?", id).First(&loan).Error
	if err != nil {
		return nil, err
	}
	return &loan, nil
}

func UpdateLoan(loan *models.Loan) error {
	return config.DB.Save(loan).Error
}

func ReturnLoan(loanID string) (*models.Loan, error) {
	var loan models.Loan

	err := config.DB.Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&loan).
			Where("id = ? AND status != ?", loanID, models.LoanStatusReturned).
			Updates(map[string]interface{}{
				"status":      models.LoanStatusReturned,
				"returned_at": time.Now(),
			})

		if result.Error != nil {
			return result.Error
		}

		if result.RowsAffected == 0 {
			return fmt.Errorf("loan already returned")
		}

		if err := tx.First(&loan, "id = ?", loanID).Error; err != nil {
			return err
		}

		return tx.Model(&models.Book{}).
			Where("id = ?", loan.BookID).
			UpdateColumn("stock", gorm.Expr("stock + 1")).Error
	})

	if err != nil {
		return nil, err
	}
	return &loan, nil
}

func CreateLoanWithDecrement(loan *models.Loan) error {
	return config.DB.Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&models.Book{}).
			Where("id = ? AND stock > 0", loan.BookID).
			UpdateColumn("stock", gorm.Expr("stock - 1"))

		if result.Error != nil {
			return result.Error
		}

		if result.RowsAffected == 0 {
			return fmt.Errorf("book out of stock")
		}

		return tx.Create(loan).Error
	})
}
