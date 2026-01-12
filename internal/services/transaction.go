package services

import (
	"errors"
	"time"

	"burung-api/internal/database"
	"burung-api/internal/models"

	"github.com/google/uuid"
)

type TransactionService struct {
	profileService *ProfileService
}

func NewTransactionService() *TransactionService {
	return &TransactionService{
		profileService: NewProfileService(),
	}
}

const (
	DepositAmount = 20000.00
	ReturnPoints  = 10
)

type BorrowRequest struct {
	MerchantID *string `json:"merchant_id"`
	CupID      *string `json:"cup_id"`
}

func (s *TransactionService) GetUserTransactions(userID string) ([]models.Transaction, error) {
	var transactions []models.Transaction
	if err := database.DB.Where("user_id = ?", userID).
		Preload("Merchant").
		Order("borrowed_at DESC").
		Find(&transactions).Error; err != nil {
		return nil, err
	}
	return transactions, nil
}

func (s *TransactionService) GetActiveRentals(userID string) ([]models.Transaction, error) {
	var transactions []models.Transaction
	if err := database.DB.Where("user_id = ? AND status = ?", userID, "borrowed").
		Preload("Merchant").
		Order("borrowed_at DESC").
		Find(&transactions).Error; err != nil {
		return nil, err
	}
	return transactions, nil
}

func (s *TransactionService) Borrow(userID string, req BorrowRequest) (*models.Transaction, error) {
	// Get user profile
	profile, err := s.profileService.GetByID(userID)
	if err != nil {
		return nil, err
	}

	// Check balance
	if profile.Balance < DepositAmount {
		return nil, errors.New("insufficient balance, minimum Rp 20.000 required")
	}

	// Deduct balance
	_, err = s.profileService.UpdateBalance(userID, -DepositAmount)
	if err != nil {
		return nil, err
	}

	// Create transaction
	transaction := models.Transaction{
		ID:            uuid.New().String(),
		UserID:        userID,
		MerchantID:    req.MerchantID,
		CupID:         req.CupID,
		Status:        "borrowed",
		DepositAmount: DepositAmount,
		BorrowedAt:    time.Now(),
	}

	if err := database.DB.Create(&transaction).Error; err != nil {
		// Refund on error
		s.profileService.UpdateBalance(userID, DepositAmount)
		return nil, err
	}

	return &transaction, nil
}

func (s *TransactionService) Return(userID string, transactionID string) (*models.Transaction, error) {
	var transaction models.Transaction
	if err := database.DB.Where("id = ? AND user_id = ? AND status = ?", transactionID, userID, "borrowed").
		First(&transaction).Error; err != nil {
		return nil, errors.New("no active rental found")
	}

	// Refund deposit
	_, err := s.profileService.UpdateBalance(userID, transaction.DepositAmount)
	if err != nil {
		return nil, err
	}

	// Add points
	_, err = s.profileService.AddPoints(userID, ReturnPoints)
	if err != nil {
		return nil, err
	}

	// Update transaction
	now := time.Now()
	points := ReturnPoints
	transaction.Status = "returned"
	transaction.ReturnedAt = &now
	transaction.PointsEarned = &points

	if err := database.DB.Save(&transaction).Error; err != nil {
		return nil, err
	}

	return &transaction, nil
}
