package handlers

import (
	"net/http"

	"burung-api/internal/middleware"
	"burung-api/internal/services"

	"github.com/gin-gonic/gin"
)

type ChallengeHandler struct {
	challengeService *services.ChallengeService
}

func NewChallengeHandler() *ChallengeHandler {
	return &ChallengeHandler{
		challengeService: services.NewChallengeService(),
	}
}

// GetChallenges godoc
// @Summary List all challenges
// @Description Get list of all available challenges
// @Tags challenges
// @Produce json
// @Success 200 {array} models.Challenge
// @Router /api/challenges [get]
func (h *ChallengeHandler) GetChallenges(c *gin.Context) {
	challenges, err := h.challengeService.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, challenges)
}

// GetChallenge godoc
// @Summary Get challenge by ID
// @Description Get single challenge details
// @Tags challenges
// @Produce json
// @Param id path string true "Challenge ID"
// @Success 200 {object} models.Challenge
// @Failure 404 {object} map[string]string
// @Router /api/challenges/{id} [get]
func (h *ChallengeHandler) GetChallenge(c *gin.Context) {
	id := c.Param("id")

	challenge, err := h.challengeService.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Challenge not found"})
		return
	}

	c.JSON(http.StatusOK, challenge)
}

// GetUserChallenges godoc
// @Summary Get user's challenges
// @Description Get all challenges joined by authenticated user
// @Tags challenges
// @Produce json
// @Security BearerAuth
// @Success 200 {array} models.UserChallenge
// @Router /api/user-challenges [get]
func (h *ChallengeHandler) GetUserChallenges(c *gin.Context) {
	userID := middleware.GetUserID(c)

	userChallenges, err := h.challengeService.GetUserChallenges(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, userChallenges)
}

// JoinChallenge godoc
// @Summary Join a challenge
// @Description Join a challenge for authenticated user
// @Tags challenges
// @Produce json
// @Security BearerAuth
// @Param challengeId path string true "Challenge ID"
// @Success 201 {object} models.UserChallenge
// @Failure 400 {object} map[string]string
// @Router /api/user-challenges/{challengeId}/join [post]
func (h *ChallengeHandler) JoinChallenge(c *gin.Context) {
	userID := middleware.GetUserID(c)
	challengeID := c.Param("challengeId")

	userChallenge, err := h.challengeService.JoinChallenge(userID, challengeID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, userChallenge)
}

type UpdateProgressRequest struct {
	Progress int `json:"progress" binding:"required"`
}

// UpdateProgress godoc
// @Summary Update challenge progress
// @Description Update progress for a user's challenge
// @Tags challenges
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "User Challenge ID"
// @Param request body UpdateProgressRequest true "Progress update"
// @Success 200 {object} models.UserChallenge
// @Failure 400 {object} map[string]string
// @Router /api/user-challenges/{id} [put]
func (h *ChallengeHandler) UpdateProgress(c *gin.Context) {
	userID := middleware.GetUserID(c)
	userChallengeID := c.Param("id")

	var req UpdateProgressRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userChallenge, err := h.challengeService.UpdateProgress(userID, userChallengeID, req.Progress)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, userChallenge)
}
