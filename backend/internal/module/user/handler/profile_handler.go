package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/job-match/backend/internal/module/user/domain"
	"github.com/job-match/backend/internal/module/user/repository"
	"github.com/job-match/backend/internal/module/user/service"
	"github.com/job-match/backend/pkg/customerrors"
	"gorm.io/gorm"
)

type ProfileHandler struct {
	svc  *service.ProfileService
	repo repository.ProfileRepository
}

func NewProfileHandler(svc *service.ProfileService, repo repository.ProfileRepository) *ProfileHandler {
	return &ProfileHandler{
		svc:  svc,
		repo: repo,
	}
}

func (h *ProfileHandler) Get(c *gin.Context) {
	userIDVal, exists := c.Get("user_id")
	if !exists {
		customerrors.Respond(c, customerrors.ErrUnauthorized("unauthorized"))
		return
	}
	userID := userIDVal.(string)

	profile, err := h.repo.GetProfileByUserID(c.Request.Context(), userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Profile doesn't exist yet, return empty structure
			c.JSON(http.StatusOK, service.UpdateProfileOutput{
				Profile:           nil,
				Experiences:       []domain.Experience{},
				LiquidExperiences: map[string]float64{},
			})
			return
		}
		_ = c.Error(err)
		customerrors.Respond(c, customerrors.ErrInternal("failed to fetch profile: "+err.Error()))
		return
	}

	experiences, err := h.repo.GetExperiencesByUserID(c.Request.Context(), userID)
	if err != nil {
		_ = c.Error(err)
		customerrors.Respond(c, customerrors.ErrInternal("failed to fetch experiences: "+err.Error()))
		return
	}

	liquidExp := h.svc.CalculateLiquidExperience(experiences)

	c.JSON(http.StatusOK, service.UpdateProfileOutput{
		Profile:           profile,
		Experiences:       experiences,
		LiquidExperiences: liquidExp,
	})
}

func (h *ProfileHandler) Update(c *gin.Context) {
	userIDVal, exists := c.Get("user_id")
	if !exists {
		customerrors.Respond(c, customerrors.ErrUnauthorized("unauthorized"))
		return
	}
	userID := userIDVal.(string)

	var req service.UpdateProfileInput
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(err)
		customerrors.Respond(c, customerrors.ErrBadRequest("invalid request body: "+err.Error()))
		return
	}
	req.UserID = userID

	out, err := h.svc.UpdateProfile(c.Request.Context(), req)
	if err != nil {
		_ = c.Error(err)
		// Treat validation errors as 400 Bad Request
		customerrors.Respond(c, customerrors.ErrBadRequest(err.Error()))
		return
	}

	c.JSON(http.StatusOK, out)
}
