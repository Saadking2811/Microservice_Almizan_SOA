package handlers

import (
	"net/http"

	"github.com/eThiqa/back/user-service/internal/dto"
	"github.com/eThiqa/back/user-service/internal/models"
	"github.com/eThiqa/back/user-service/internal/repository"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// ProfileHandler handles profile CRUD operations.
type ProfileHandler struct {
	profileRepo *repository.ProfileRepository
}

// NewProfileHandler creates a new ProfileHandler.
func NewProfileHandler(pr *repository.ProfileRepository) *ProfileHandler {
	return &ProfileHandler{profileRepo: pr}
}

// CreateProfile is called (internally) after auth-service registration to create
// an empty profile stub with the same ID, email & role.
// POST /users/profile
func (h *ProfileHandler) CreateProfile(c *gin.Context) {
	var req dto.CreateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: err.Error()})
		return
	}

	id, err := uuid.Parse(req.ID)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid UUID"})
		return
	}

	// Check if profile already exists
	existing, err := h.profileRepo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "database error"})
		return
	}
	if existing != nil {
		c.JSON(http.StatusConflict, dto.ErrorResponse{Error: "profile already exists"})
		return
	}

	profile := &models.Profile{
		ID:       id,
		Email:    req.Email,
		Role:     req.Role,
		Verified: false,
		IsActive: true,
	}

	if err := h.profileRepo.Create(profile); err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "failed to create profile"})
		return
	}

	c.JSON(http.StatusCreated, dto.APIResponse{
		Success: true,
		Message: "profile created",
		Data:    profile,
	})
}

// GetMyProfile returns the authenticated user's own profile.
// GET /users/profile/me
func (h *ProfileHandler) GetMyProfile(c *gin.Context) {
	userID := c.GetString("userID")
	id, _ := uuid.Parse(userID)

	profile, err := h.profileRepo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "database error"})
		return
	}
	if profile == nil {
		c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "profile not found"})
		return
	}

	c.JSON(http.StatusOK, dto.APIResponse{Success: true, Data: profile})
}

// GetProfile returns a profile by ID (self or admin).
// GET /users/profile/:id
func (h *ProfileHandler) GetProfile(c *gin.Context) {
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
		c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "profile not found"})
		return
	}

	c.JSON(http.StatusOK, dto.APIResponse{Success: true, Data: profile})
}

// UpdateProfile updates the authenticated user's own profile.
// PUT /users/profile/me
func (h *ProfileHandler) UpdateProfile(c *gin.Context) {
	var req dto.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: err.Error()})
		return
	}

	userID := c.GetString("userID")
	id, _ := uuid.Parse(userID)

	profile, err := h.profileRepo.Update(id,
		deref(req.FirstName), deref(req.LastName),
		deref(req.Phone), deref(req.AvatarURL), deref(req.Bio),
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "failed to update profile"})
		return
	}
	if profile == nil {
		c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "profile not found"})
		return
	}

	c.JSON(http.StatusOK, dto.APIResponse{
		Success: true,
		Message: "profile updated",
		Data:    profile,
	})
}

// deref safely dereferences a string pointer, returning "" if nil.
func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
