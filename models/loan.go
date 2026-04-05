package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type LoanStatus string

const (
	LoanStatusPending  LoanStatus = "pending"
	LoanStatusReturned LoanStatus = "returned"
	LoanStatusLoaned   LoanStatus = "loaned"
)

type Loan struct {
	ID         uuid.UUID      `gorm:"type=uuid;primaryKey" json:"id"`
	UserID     uuid.UUID      `gorm:"not null" json:"user_id"`
	BookID     uuid.UUID      `gorm:"not null" json:"book_id"`
	User       User           `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Book       Book           `gorm:"foreignKey:BookID" json:"book,omitempty"`
	Status     LoanStatus     `gorm:"default:pending" json:"status"`
	BorrowedAt time.Time      `json:"borrowed_at"`
	ReturnedAt *time.Time     `json:"returned_at"` // pointer = nullable
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}

func (l *Loan) BeforeCreate(tx *gorm.DB) (err error) {
	l.ID = uuid.New()
	return nil
}
