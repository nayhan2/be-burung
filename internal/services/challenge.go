package services

import (
	"errors"
	"time"

	"burung-api/internal/database"
	"burung-api/internal/models"

	"github.com/google/uuid"
)

type ChallengeService struct{}

func NewChallengeService() *ChallengeService {
	return &ChallengeService{}
}

func (s *ChallengeService) GetAll() ([]models.Challenge, error) {
	var challenges []models.Challenge
	if err := database.DB.Find(&challenges).Error; err != nil {
		return nil, err
	}
	return challenges, nil
}

func (s *ChallengeService) GetByID(id string) (*models.Challenge, error) {
	var challenge models.Challenge
	if err := database.DB.Where("id = ?", id).First(&challenge).Error; err != nil {
		return nil, err
	}
	return &challenge, nil
}

func (s *ChallengeService) GetUserChallenges(userID string) ([]models.UserChallenge, error) {
	var userChallenges []models.UserChallenge
	if err := database.DB.Where("user_id = ?", userID).
		Preload("Challenge").
		Find(&userChallenges).Error; err != nil {
		return nil, err
	}
	return userChallenges, nil
}

func (s *ChallengeService) JoinChallenge(userID string, challengeID string) (*models.UserChallenge, error) {
	// Check if challenge exists
	var challenge models.Challenge
	if err := database.DB.Where("id = ?", challengeID).First(&challenge).Error; err != nil {
		return nil, errors.New("challenge not found")
	}

	// Check if already joined
	var existing models.UserChallenge
	if err := database.DB.Where("user_id = ? AND challenge_id = ?", userID, challengeID).First(&existing).Error; err == nil {
		return nil, errors.New("already joined this challenge")
	}

	userChallenge := models.UserChallenge{
		ID:              uuid.New().String(),
		UserID:          userID,
		ChallengeID:     challengeID,
		CurrentProgress: 0,
		Completed:       false,
		StartedAt:       time.Now(),
	}

	if err := database.DB.Create(&userChallenge).Error; err != nil {
		return nil, err
	}

	// Load the challenge relation
	database.DB.Preload("Challenge").First(&userChallenge, "id = ?", userChallenge.ID)

	return &userChallenge, nil
}

func (s *ChallengeService) UpdateProgress(userID string, userChallengeID string, progress int) (*models.UserChallenge, error) {
	var userChallenge models.UserChallenge
	if err := database.DB.Where("id = ? AND user_id = ?", userChallengeID, userID).
		Preload("Challenge").
		First(&userChallenge).Error; err != nil {
		return nil, errors.New("user challenge not found")
	}

	userChallenge.CurrentProgress = progress

	// Check if completed
	if userChallenge.Challenge != nil && progress >= userChallenge.Challenge.TargetCups {
		userChallenge.Completed = true
		now := time.Now()
		userChallenge.CompletedAt = &now
	}

	if err := database.DB.Save(&userChallenge).Error; err != nil {
		return nil, err
	}

	return &userChallenge, nil
}
