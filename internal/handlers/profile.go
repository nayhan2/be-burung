package handlers

import (
	"net/http"

	"burung-api/internal/middleware"
	"burung-api/internal/services"

	"github.com/gin-gonic/gin"
)

type ProfileHandler struct {
	profileService *services.ProfileService
}

func NewProfileHandler() *ProfileHandler {
	return &ProfileHandler{
		profileService: services.NewProfileService(),
	}
}

// GetProfile godoc
// @Summary Get current user profile
// @Description Get profile of authenticated user
// @Tags profile
// @Produce json
// @Security BearerAuth
// @Success 200 {object} models.Profile
// @Failure 401 {object} map[string]string
// @Router /api/profile [get]
func (h *ProfileHandler) GetProfile(c *gin.Context) {
	userID := middleware.GetUserID(c)

	profile, err := h.profileService.GetByID(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Profile not found"})
		return
	}

	c.JSON(http.StatusOK, profile)
}

// UpdateProfile godoc
// @Summary Update user profile
// @Description Update profile of authenticated user
// @Tags profile
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body services.UpdateProfileRequest true "Update request"
// @Success 200 {object} models.Profile
// @Failure 400 {object} map[string]string
// @Router /api/profile [put]
func (h *ProfileHandler) UpdateProfile(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var req services.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	profile, err := h.profileService.Update(userID, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, profile)
}

// UpdateBalance godoc
// @Summary Update user balance
// @Description Top up or withdraw balance
// @Tags profile
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body services.UpdateBalanceRequest true "Balance update"
// @Success 200 {object} models.Profile
// @Failure 400 {object} map[string]string
// @Router /api/profile/balance [put]
func (h *ProfileHandler) UpdateBalance(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var req services.UpdateBalanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	profile, err := h.profileService.UpdateBalance(userID, req.Amount)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, profile)
}
