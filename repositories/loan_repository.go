package repositories

import (
	"rplibrary/config"
	"rplibrary/models"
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
