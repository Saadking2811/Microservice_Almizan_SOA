package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/eThiqa/back/user-service/internal/dto"
	"github.com/eThiqa/back/user-service/internal/models"
	"github.com/eThiqa/back/user-service/internal/repository"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// CommissionHandler handles commission member endpoints.
type CommissionHandler struct {
	commissionRepo *repository.CommissionRepository
}

// NewCommissionHandler creates a new CommissionHandler.
func NewCommissionHandler(cr *repository.CommissionRepository) *CommissionHandler {
	return &CommissionHandler{commissionRepo: cr}
}

// CreateMember adds a new commission member (admin only).
// POST /users/commission
func (h *CommissionHandler) CreateMember(c *gin.Context) {
	var req dto.CreateCommissionMemberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: err.Error()})
		return
	}

	profileID, err := uuid.Parse(req.ProfileID)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid profile UUID"})
		return
	}

	var appointedAt *time.Time
	if req.AppointedAt != nil {
		t, err := time.Parse("2006-01-02", *req.AppointedAt)
		if err != nil {
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "appointed_at must be YYYY-MM-DD"})
			return
		}
		appointedAt = &t
	}

	member := &models.CommissionMember{
		ProfileID:      profileID,
		CommissionType: req.CommissionType,
		Organism:       req.Organism,
		Title:          req.Title,
		Speciality:     req.Speciality,
		IsActive:       true,
		AppointedAt:    appointedAt,
	}

	if err := h.commissionRepo.Create(member); err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "failed to create commission member"})
		return
	}

	c.JSON(http.StatusCreated, dto.APIResponse{
		Success: true,
		Message: "commission member added",
		Data:    member,
	})
}

// GetMyMemberships returns commission memberships for the current user.
// GET /users/commission/me
func (h *CommissionHandler) GetMyMemberships(c *gin.Context) {
	userID := c.GetString("userID")
	id, _ := uuid.Parse(userID)

	members, err := h.commissionRepo.GetByProfileID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "database error"})
		return
	}

	c.JSON(http.StatusOK, dto.APIResponse{Success: true, Data: members})
}

// ListByType returns all commission members of a given type (admin).
// GET /users/commission?type=ouverture_plis&page=1&limit=20
func (h *CommissionHandler) ListByType(c *gin.Context) {
	commType := c.Query("type")
	if commType == "" {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "type query parameter is required"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	members, total, err := h.commissionRepo.ListByType(commType, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "database error"})
		return
	}

	totalPages := (total + int64(limit) - 1) / int64(limit)
	c.JSON(http.StatusOK, dto.PaginatedResponse{
		Success:    true,
		Data:       members,
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	})
}

// UpdateMember updates a commission member (admin).
// PUT /users/commission/:id
func (h *CommissionHandler) UpdateMember(c *gin.Context) {
	memberID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid UUID"})
		return
	}

	existing, err := h.commissionRepo.GetByID(memberID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "database error"})
		return
	}
	if existing == nil {
		c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "commission member not found"})
		return
	}

	var req dto.UpdateCommissionMemberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: err.Error()})
		return
	}

	if req.CommissionType != nil {
		existing.CommissionType = *req.CommissionType
	}
	if req.Organism != nil {
		existing.Organism = *req.Organism
	}
	if req.Title != nil {
		existing.Title = *req.Title
	}
	if req.Speciality != nil {
		existing.Speciality = *req.Speciality
	}
	if req.IsActive != nil {
		existing.IsActive = *req.IsActive
	}

	if err := h.commissionRepo.Update(existing); err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "failed to update commission member"})
		return
	}

	c.JSON(http.StatusOK, dto.APIResponse{
		Success: true,
		Message: "commission member updated",
		Data:    existing,
	})
}

// DeleteMember removes a commission member (admin).
// DELETE /users/commission/:id
func (h *CommissionHandler) DeleteMember(c *gin.Context) {
	memberID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid UUID"})
		return
	}

	if err := h.commissionRepo.Delete(memberID); err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "failed to delete commission member"})
		return
	}

	c.JSON(http.StatusOK, dto.APIResponse{
		Success: true,
		Message: "commission member deleted",
	})
}
