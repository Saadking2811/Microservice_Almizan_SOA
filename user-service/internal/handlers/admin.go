package handlers

import (
	"math"
	"net/http"
	"strconv"

	"github.com/eThiqa/back/user-service/internal/dto"
	"github.com/eThiqa/back/user-service/internal/repository"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// AdminHandler handles admin-only user management endpoints.
type AdminHandler struct {
	profileRepo *repository.ProfileRepository
	oeRepo      *repository.OERepository
	scRepo      *repository.SCRepository
}

// NewAdminHandler creates a new AdminHandler.
func NewAdminHandler(pr *repository.ProfileRepository, oe *repository.OERepository, sc *repository.SCRepository) *AdminHandler {
	return &AdminHandler{profileRepo: pr, oeRepo: oe, scRepo: sc}
}

// ListUsers returns a paginated list of all users.
// GET /users/admin/list?page=1&limit=20&role=operateur_economique
func (h *AdminHandler) ListUsers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	roleFilter := c.Query("role")

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	profiles, total, err := h.profileRepo.List(page, limit, roleFilter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "database error"})
		return
	}

	totalPages := int64(math.Ceil(float64(total) / float64(limit)))
	c.JSON(http.StatusOK, dto.PaginatedResponse{
		Success:    true,
		Data:       profiles,
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	})
}

// GetUser returns a full user view (profile + role-specific data) by ID.
// GET /users/admin/:id
func (h *AdminHandler) GetUser(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid UUID"})
		return
	}

	profile, err := h.profileRepo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "database error"})
		return
	}
	if profile == nil {
		c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "user not found"})
		return
	}

	// Build a composite view
	result := gin.H{"profile": profile}

	switch profile.Role {
	case "operateur_economique":
		if oe, err := h.oeRepo.GetByID(id); err == nil && oe != nil {
			result["operateur_economique"] = oe
		}
	case "service_contractant":
		if sc, err := h.scRepo.GetByID(id); err == nil && sc != nil {
			result["service_contractant"] = sc
		}
	}

	c.JSON(http.StatusOK, dto.APIResponse{Success: true, Data: result})
}

// VerifyUser toggles the verified status of a user.
// PUT /users/admin/:id/verify
func (h *AdminHandler) VerifyUser(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid UUID"})
		return
	}

	var req dto.VerifyUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: err.Error()})
		return
	}

	profile, err := h.profileRepo.SetVerified(id, req.Verified)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "failed to update verification"})
		return
	}
	if profile == nil {
		c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "user not found"})
		return
	}

	c.JSON(http.StatusOK, dto.APIResponse{
		Success: true,
		Message: "verification status updated",
		Data:    profile,
	})
}

// ChangeRole changes the role of a user.
// PUT /users/admin/:id/role
func (h *AdminHandler) ChangeRole(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid UUID"})
		return
	}

	var req dto.ChangeRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: err.Error()})
		return
	}

	profile, err := h.profileRepo.SetRole(id, req.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "failed to change role"})
		return
	}
	if profile == nil {
		c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "user not found"})
		return
	}

	c.JSON(http.StatusOK, dto.APIResponse{
		Success: true,
		Message: "role updated",
		Data:    profile,
	})
}

// DeactivateUser soft-deletes a user.
// DELETE /users/admin/:id
func (h *AdminHandler) DeactivateUser(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid UUID"})
		return
	}

	if err := h.profileRepo.SetActive(id, false); err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "failed to deactivate user"})
		return
	}

	c.JSON(http.StatusOK, dto.APIResponse{
		Success: true,
		Message: "user deactivated",
	})
}

// SearchUsers searches profiles by name/email.
// GET /users/admin/search?q=ahmed&limit=10
func (h *AdminHandler) SearchUsers(c *gin.Context) {
	q := c.Query("q")
	if q == "" {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "q query parameter is required"})
		return
	}

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if limit < 1 || limit > 100 {
		limit = 20
	}

	profiles, err := h.profileRepo.Search(q, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "search failed"})
		return
	}

	c.JSON(http.StatusOK, dto.APIResponse{Success: true, Data: profiles})
}
