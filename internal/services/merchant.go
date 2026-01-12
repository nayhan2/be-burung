package services

import (
	"burung-api/internal/database"
	"burung-api/internal/models"
)

type MerchantService struct{}

func NewMerchantService() *MerchantService {
	return &MerchantService{}
}

func (s *MerchantService) GetAll() ([]models.Merchant, error) {
	var merchants []models.Merchant
	if err := database.DB.Order("name").Find(&merchants).Error; err != nil {
		return nil, err
	}
	return merchants, nil
}

func (s *MerchantService) GetByID(id string) (*models.Merchant, error) {
	var merchant models.Merchant
	if err := database.DB.Where("id = ?", id).First(&merchant).Error; err != nil {
		return nil, err
	}
	return &merchant, nil
}

func (s *MerchantService) Search(query string) ([]models.Merchant, error) {
	var merchants []models.Merchant
	searchQuery := "%" + query + "%"
	if err := database.DB.Where("name ILIKE ? OR location_name ILIKE ?", searchQuery, searchQuery).
		Order("name").Find(&merchants).Error; err != nil {
		return nil, err
	}
	return merchants, nil
}
