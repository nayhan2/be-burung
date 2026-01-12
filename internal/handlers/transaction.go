package handlers

import (
	"net/http"

	"burung-api/internal/middleware"
	"burung-api/internal/services"

	"github.com/gin-gonic/gin"
)

type TransactionHandler struct {
	transactionService *services.TransactionService
}

func NewTransactionHandler() *TransactionHandler {
	return &TransactionHandler{
		transactionService: services.NewTransactionService(),
	}
}

// GetTransactions godoc
// @Summary Get user transactions
// @Description Get all transactions for authenticated user
// @Tags transactions
// @Produce json
// @Security BearerAuth
// @Success 200 {array} models.Transaction
// @Router /api/transactions [get]
func (h *TransactionHandler) GetTransactions(c *gin.Context) {
	userID := middleware.GetUserID(c)

	transactions, err := h.transactionService.GetUserTransactions(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, transactions)
}

// GetActiveRentals godoc
// @Summary Get active rentals
// @Description Get all active rentals for authenticated user
// @Tags transactions
// @Produce json
// @Security BearerAuth
// @Success 200 {array} models.Transaction
// @Router /api/transactions/active [get]
func (h *TransactionHandler) GetActiveRentals(c *gin.Context) {
	userID := middleware.GetUserID(c)

	transactions, err := h.transactionService.GetActiveRentals(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, transactions)
}

// Borrow godoc
// @Summary Borrow a cup
// @Description Borrow a cup with deposit deduction
// @Tags transactions
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body services.BorrowRequest true "Borrow request"
// @Success 201 {object} models.Transaction
// @Failure 400 {object} map[string]string
// @Router /api/transactions/borrow [post]
func (h *TransactionHandler) Borrow(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var req services.BorrowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	transaction, err := h.transactionService.Borrow(userID, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, transaction)
}

// Return godoc
// @Summary Return a cup
// @Description Return a borrowed cup, refund deposit and earn points
// @Tags transactions
// @Produce json
// @Security BearerAuth
// @Param id path string true "Transaction ID"
// @Success 200 {object} models.Transaction
// @Failure 400 {object} map[string]string
// @Router /api/transactions/return/{id} [post]
func (h *TransactionHandler) Return(c *gin.Context) {
	userID := middleware.GetUserID(c)
	transactionID := c.Param("id")

	transaction, err := h.transactionService.Return(userID, transactionID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, transaction)
}
