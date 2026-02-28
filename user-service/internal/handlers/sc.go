package handlers

import (
	"net/http"

	"github.com/eThiqa/back/user-service/internal/dto"
	"github.com/eThiqa/back/user-service/internal/models"
	"github.com/eThiqa/back/user-service/internal/repository"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// SCHandler handles service contractant-specific endpoints.
type SCHandler struct {
	scRepo      *repository.SCRepository
	profileRepo *repository.ProfileRepository
}

// NewSCHandler creates a new SCHandler.
func NewSCHandler(sc *repository.SCRepository, pr *repository.ProfileRepository) *SCHandler {
	return &SCHandler{scRepo: sc, profileRepo: pr}
}

// GetMySC returns the SC data linked to the current user.
// GET /users/sc/profile
func (h *SCHandler) GetMySC(c *gin.Context) {
	role := c.GetString("userRole")
	if role != "service_contractant" {
		c.JSON(http.StatusForbidden, dto.ErrorResponse{Error: "only services contractants can access this"})
		return
	}

	userID := c.GetString("userID")
	id, _ := uuid.Parse(userID)

	sc, err := h.scRepo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "database error"})
		return
	}
	if sc == nil {
		c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "SC profile not found"})
		return
	}

	c.JSON(http.StatusOK, dto.APIResponse{Success: true, Data: sc})
}

// UpdateMySC updates (or creates) the SC data for the current user.
// PUT /users/sc/profile
func (h *SCHandler) UpdateMySC(c *gin.Context) {
	role := c.GetString("userRole")
	if role != "service_contractant" {
		c.JSON(http.StatusForbidden, dto.ErrorResponse{Error: "only services contractants can access this"})
		return
	}

	var req dto.UpdateSCRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: err.Error()})
		return
	}

	userID := c.GetString("userID")
	id, _ := uuid.Parse(userID)

	sc := &models.ServiceContractant{
		ID:            id,
		OrganismName:  deref(req.OrganismName),
		OrganismType:  deref(req.OrganismType),
		Sector:        deref(req.Sector),
		FunctionTitle: deref(req.FunctionTitle),
		Address:       deref(req.Address),
		Wilaya:        deref(req.Wilaya),
		Commune:       deref(req.Commune),
		BudgetCode:    deref(req.BudgetCode),
	}

	if err := h.scRepo.Upsert(sc); err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "failed to save SC data"})
		return
	}

	c.JSON(http.StatusOK, dto.APIResponse{
		Success: true,
		Message: "SC profile saved",
		Data:    sc,
	})
}

// GetSCByID returns an SC record by profile ID (admin usage).
// GET /users/sc/:id
func (h *SCHandler) GetSCByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid UUID"})
		return
	}
	sc, err := h.scRepo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "database error"})
		return
	}
	if sc == nil {
		c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "SC profile not found"})
		return
	}
	c.JSON(http.StatusOK, dto.APIResponse{Success: true, Data: sc})
}
