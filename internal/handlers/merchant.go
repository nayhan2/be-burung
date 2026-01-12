package handlers

import (
	"net/http"

	"burung-api/internal/services"

	"github.com/gin-gonic/gin"
)

type MerchantHandler struct {
	merchantService *services.MerchantService
}

func NewMerchantHandler() *MerchantHandler {
	return &MerchantHandler{
		merchantService: services.NewMerchantService(),
	}
}

// GetMerchants godoc
// @Summary List all merchants
// @Description Get list of all merchants (cafes and dropboxes)
// @Tags merchants
// @Produce json
// @Param search query string false "Search query"
// @Success 200 {array} models.Merchant
// @Router /api/merchants [get]
func (h *MerchantHandler) GetMerchants(c *gin.Context) {
	searchQuery := c.Query("search")

	var merchants []any
	var err error

	if searchQuery != "" {
		merchants2, e := h.merchantService.Search(searchQuery)
		merchants = make([]any, len(merchants2))
		for i, m := range merchants2 {
			merchants[i] = m
		}
		err = e
	} else {
		merchants2, e := h.merchantService.GetAll()
		merchants = make([]any, len(merchants2))
		for i, m := range merchants2 {
			merchants[i] = m
		}
		err = e
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, merchants)
}

// GetMerchant godoc
// @Summary Get merchant by ID
// @Description Get single merchant details
// @Tags merchants
// @Produce json
// @Param id path string true "Merchant ID"
// @Success 200 {object} models.Merchant
// @Failure 404 {object} map[string]string
// @Router /api/merchants/{id} [get]
func (h *MerchantHandler) GetMerchant(c *gin.Context) {
	id := c.Param("id")

	merchant, err := h.merchantService.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Merchant not found"})
		return
	}

	c.JSON(http.StatusOK, merchant)
}
