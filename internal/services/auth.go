package services

import (
	"errors"
	"time"

	"burung-api/internal/config"
	"burung-api/internal/database"
	"burung-api/internal/models"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct{}

func NewAuthService() *AuthService {
	return &AuthService{}
}

type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	Name     string `json:"name"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type AuthResponse struct {
	Token   string         `json:"token"`
	Profile models.Profile `json:"profile"`
}

func (s *AuthService) Register(req RegisterRequest) (*AuthResponse, error) {
	// Check if email exists
	var existingProfile models.Profile
	if err := database.DB.Where("email = ?", req.Email).First(&existingProfile).Error; err == nil {
		return nil, errors.New("email already registered")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	name := req.Name
	if name == "" {
		name = "Pengguna Baru"
	}

	profile := models.Profile{
		ID:             uuid.New().String(),
		Email:          &req.Email,
		Name:           name,
		Password:       string(hashedPassword),
		GreenPoints:    0,
		CupsSavedCount: 0,
		Balance:        50000.00,
		MembershipTier: "Bronze",
	}

	if err := database.DB.Create(&profile).Error; err != nil {
		return nil, err
	}

	token, err := s.generateToken(profile.ID, req.Email)
	if err != nil {
		return nil, err
	}

	return &AuthResponse{
		Token:   token,
		Profile: profile,
	}, nil
}

func (s *AuthService) Login(req LoginRequest) (*AuthResponse, error) {
	var profile models.Profile
	if err := database.DB.Where("email = ?", req.Email).First(&profile).Error; err != nil {
		return nil, errors.New("invalid email or password")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(profile.Password), []byte(req.Password)); err != nil {
		return nil, errors.New("invalid email or password")
	}

	token, err := s.generateToken(profile.ID, req.Email)
	if err != nil {
		return nil, err
	}

	return &AuthResponse{
		Token:   token,
		Profile: profile,
	}, nil
}

func (s *AuthService) generateToken(userID, email string) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"email":   email,
		"exp":     time.Now().Add(24 * 7 * time.Hour).Unix(),
		"iat":     time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(config.AppConfig.JWTSecret))
}
