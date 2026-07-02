package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/job-match/backend/internal/module/company/service"
	"github.com/job-match/backend/pkg/customerrors"
)

type CompanyHandler struct {
	svc *service.CompanyService
}

func NewCompanyHandler(svc *service.CompanyService) *CompanyHandler {
	return &CompanyHandler{svc: svc}
}

// respondError converte erros de negócio (ProblemDetail) ou falhas internas em RFC 7807.
func respondError(c *gin.Context, err error) {
	var problem *customerrors.ProblemDetail
	if errors.As(err, &problem) {
		customerrors.Respond(c, problem)
		return
	}
	_ = c.Error(err)
	customerrors.Respond(c, customerrors.ErrInternal(err.Error()))
}

func (h *CompanyHandler) Create(c *gin.Context) {
	userID := c.GetString("user_id")

	var input service.CompanyInput
	if err := c.ShouldBindJSON(&input); err != nil {
		customerrors.Respond(c, customerrors.ErrBadRequest("invalid request body: "+err.Error()))
		return
	}

	company, err := h.svc.Create(c.Request.Context(), userID, input)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, company)
}

func (h *CompanyHandler) GetMine(c *gin.Context) {
	userID := c.GetString("user_id")

	company, err := h.svc.GetMine(c.Request.Context(), userID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, company)
}

func (h *CompanyHandler) Update(c *gin.Context) {
	userID := c.GetString("user_id")

	var input service.CompanyInput
	if err := c.ShouldBindJSON(&input); err != nil {
		customerrors.Respond(c, customerrors.ErrBadRequest("invalid request body: "+err.Error()))
		return
	}

	company, err := h.svc.Update(c.Request.Context(), userID, input)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, company)
}
