package services

import (
	"burung-api/internal/database"
	"burung-api/internal/models"
)

type ProfileService struct{}

func NewProfileService() *ProfileService {
	return &ProfileService{}
}

type UpdateProfileRequest struct {
	Name      string  `json:"name"`
	AvatarURL *string `json:"avatar_url"`
}

type UpdateBalanceRequest struct {
	Amount float64 `json:"amount" binding:"required"`
}

func (s *ProfileService) GetByID(userID string) (*models.Profile, error) {
	var profile models.Profile
	if err := database.DB.Where("id = ?", userID).First(&profile).Error; err != nil {
		return nil, err
	}
	return &profile, nil
}

func (s *ProfileService) Update(userID string, req UpdateProfileRequest) (*models.Profile, error) {
	var profile models.Profile
	if err := database.DB.Where("id = ?", userID).First(&profile).Error; err != nil {
		return nil, err
	}

	if req.Name != "" {
		profile.Name = req.Name
	}
	if req.AvatarURL != nil {
		profile.AvatarURL = req.AvatarURL
	}

	if err := database.DB.Save(&profile).Error; err != nil {
		return nil, err
	}

	return &profile, nil
}

func (s *ProfileService) UpdateBalance(userID string, amount float64) (*models.Profile, error) {
	var profile models.Profile
	if err := database.DB.Where("id = ?", userID).First(&profile).Error; err != nil {
		return nil, err
	}

	profile.Balance += amount

	if err := database.DB.Save(&profile).Error; err != nil {
		return nil, err
	}

	return &profile, nil
}

func (s *ProfileService) AddPoints(userID string, points int) (*models.Profile, error) {
	var profile models.Profile
	if err := database.DB.Where("id = ?", userID).First(&profile).Error; err != nil {
		return nil, err
	}

	profile.GreenPoints += points
	profile.CupsSavedCount += 1

	// Update membership tier based on points
	if profile.GreenPoints >= 1000 {
		profile.MembershipTier = "Platinum"
	} else if profile.GreenPoints >= 500 {
		profile.MembershipTier = "Gold"
	} else if profile.GreenPoints >= 200 {
		profile.MembershipTier = "Silver"
	}

	if err := database.DB.Save(&profile).Error; err != nil {
		return nil, err
	}

	return &profile, nil
}
