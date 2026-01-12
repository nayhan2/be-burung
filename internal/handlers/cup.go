package handlers

import (
	"net/http"

	"burung-api/internal/database"
	"burung-api/internal/models"

	"github.com/gin-gonic/gin"
)

type CupHandler struct{}

func NewCupHandler() *CupHandler {
	return &CupHandler{}
}

// GetCups godoc
// @Summary List all cups
// @Description Get list of all cups
// @Tags cups
// @Produce json
// @Param status query string false "Filter by status (available, borrowed, returned)"
// @Success 200 {array} models.Cup
// @Router /api/cups [get]
func (h *CupHandler) GetCups(c *gin.Context) {
	status := c.Query("status")

	var cups []models.Cup
	query := database.DB.Preload("Merchant")

	if status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Find(&cups).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, cups)
}

// GetCup godoc
// @Summary Get cup by ID
// @Description Get single cup details
// @Tags cups
// @Produce json
// @Param id path string true "Cup ID"
// @Success 200 {object} models.Cup
// @Failure 404 {object} map[string]string
// @Router /api/cups/{id} [get]
func (h *CupHandler) GetCup(c *gin.Context) {
	id := c.Param("id")

	var cup models.Cup
	if err := database.DB.Preload("Merchant").Where("id = ?", id).First(&cup).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Cup not found"})
		return
	}

	c.JSON(http.StatusOK, cup)
}
