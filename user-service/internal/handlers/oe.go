package handlers

import (
	"net/http"

	"github.com/eThiqa/back/user-service/internal/dto"
	"github.com/eThiqa/back/user-service/internal/models"
	"github.com/eThiqa/back/user-service/internal/repository"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// OEHandler handles opérateur économique-specific endpoints.
type OEHandler struct {
	oeRepo      *repository.OERepository
	profileRepo *repository.ProfileRepository
}

// NewOEHandler creates a new OEHandler.
func NewOEHandler(oe *repository.OERepository, pr *repository.ProfileRepository) *OEHandler {
	return &OEHandler{oeRepo: oe, profileRepo: pr}
}

// GetMyOE returns the OE data linked to the current user.
// GET /users/oe/profile
func (h *OEHandler) GetMyOE(c *gin.Context) {
	userID := c.GetString("userID")
	id, _ := uuid.Parse(userID)

	// Ensure role is operateur_economique
	role := c.GetString("userRole")
	if role != "operateur_economique" {
		c.JSON(http.StatusForbidden, dto.ErrorResponse{Error: "only opérateurs économiques can access this"})
		return
	}

	oe, err := h.oeRepo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "database error"})
		return
	}
	if oe == nil {
		c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "OE profile not found"})
		return
	}

	c.JSON(http.StatusOK, dto.APIResponse{Success: true, Data: oe})
}

// UpdateMyOE updates (or creates) the OE data for the current user.
// PUT /users/oe/profile
func (h *OEHandler) UpdateMyOE(c *gin.Context) {
	role := c.GetString("userRole")
	if role != "operateur_economique" {
		c.JSON(http.StatusForbidden, dto.ErrorResponse{Error: "only opérateurs économiques can access this"})
		return
	}

	var req dto.UpdateOERequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: err.Error()})
		return
	}

	userID := c.GetString("userID")
	id, _ := uuid.Parse(userID)

	oe := &models.OperateurEconomique{
		ID:            id,
		CompanyName:   deref(req.CompanyName),
		NIF:           req.NIF,
		NIS:           req.NIS,
		RCNumber:      req.RCNumber,
		Capital:       derefFloat(req.Capital),
		LegalForm:     deref(req.LegalForm),
		Sector:        deref(req.Sector),
		Address:       deref(req.Address),
		Wilaya:        deref(req.Wilaya),
		Commune:       deref(req.Commune),
		Website:       deref(req.Website),
		YearFounded:   req.YearFounded,
		EmployeeCount: derefInt(req.EmployeeCount),
	}

	if err := h.oeRepo.Upsert(oe); err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "failed to save OE data"})
		return
	}

	c.JSON(http.StatusOK, dto.APIResponse{
		Success: true,
		Message: "OE profile saved",
		Data:    oe,
	})
}

// GetOEByID returns an OE record by profile ID (admin usage).
// GET /users/oe/:id
func (h *OEHandler) GetOEByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid UUID"})
		return
	}
	oe, err := h.oeRepo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "database error"})
		return
	}
	if oe == nil {
		c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "OE profile not found"})
		return
	}
	c.JSON(http.StatusOK, dto.APIResponse{Success: true, Data: oe})
}

func derefFloat(f *float64) float64 {
	if f == nil {
		return 0
	}
	return *f
}

func derefInt(i *int) int {
	if i == nil {
		return 0
	}
	return *i
}
