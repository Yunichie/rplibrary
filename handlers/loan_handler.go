package handlers

import (
	"net/http"
	"rplibrary/middleware"
	"rplibrary/models"
	"rplibrary/repositories"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type BorrowRequest struct {
	BookID string `json:"book_id" binding:"required,uuid"`
}

func BorrowBook(c *gin.Context) {
	var req BorrowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := middleware.GetUserID(c)

	_, err := repositories.FindBookByID(req.BookID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Book not found"})
		return
	}

	parsedUserID, err := uuid.Parse(userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	parsedBookID, err := uuid.Parse(req.BookID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid book ID"})
		return
	}

	loan := models.Loan{
		UserID:     parsedUserID,
		BookID:     parsedBookID,
		Status:     models.LoanStatusLoaned,
		BorrowedAt: time.Now(),
	}

	if err := repositories.CreateLoanWithDecrement(&loan); err != nil {
		if err.Error() == "book out of stock" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Book is out of stock"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to borrow book"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Book borrowed successfully",
		"data":    loan,
	})
}

func GetMyLoans(c *gin.Context) {
	userID := middleware.GetUserID(c)

	loans, err := repositories.FindLoansByUserID(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch loans"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Loans fetched successfully",
		"data":    loans,
	})
}

func GetAllLoans(c *gin.Context) {
	loans, err := repositories.FindAllLoans()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch loans"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "All loans fetched successfully",
		"data":    loans,
	})
}

func ReturnBook(c *gin.Context) {
	loanID := c.Param("id")

	_, err := repositories.FindLoanByID(loanID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Loan not found"})
		return
	}

	loan, err := repositories.ReturnLoan(loanID)
	if err != nil {
		if err.Error() == "loan already returned" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Book already returned"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process return"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Book returned successfully", "data": loan})
}
