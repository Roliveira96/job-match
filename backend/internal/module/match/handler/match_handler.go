package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/job-match/backend/internal/module/match/service"
	"github.com/job-match/backend/pkg/customerrors"
)

type MatchHandler struct {
	svc *service.MatchService
}

func NewMatchHandler(svc *service.MatchService) *MatchHandler {
	return &MatchHandler{svc: svc}
}

func respondError(c *gin.Context, err error) {
	var problem *customerrors.ProblemDetail
	if errors.As(err, &problem) {
		customerrors.Respond(c, problem)
		return
	}
	_ = c.Error(err)
	customerrors.Respond(c, customerrors.ErrInternal(err.Error()))
}

type decisionInput struct {
	Action string `json:"action"` // liked | skipped
}

// Queue — fila de perfis prematchados para o swipe da empresa.
func (h *MatchHandler) Queue(c *gin.Context) {
	cards, err := h.svc.Queue(c.Request.Context(), c.GetString("user_id"), c.Param("id"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, cards)
}

// Funnel — pipeline completo da vaga agrupado por estágio.
func (h *MatchHandler) Funnel(c *gin.Context) {
	funnel, err := h.svc.GetFunnel(c.Request.Context(), c.GetString("user_id"), c.Param("id"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, funnel)
}

// CompanyDecision — like/skip da empresa sobre um candidato.
func (h *MatchHandler) CompanyDecision(c *gin.Context) {
	var input decisionInput
	if err := c.ShouldBindJSON(&input); err != nil {
		customerrors.Respond(c, customerrors.ErrBadRequest("invalid request body: "+err.Error()))
		return
	}

	result, err := h.svc.CompanyDecide(
		c.Request.Context(),
		c.GetString("user_id"),
		c.Param("id"),
		c.Param("userId"),
		input.Action,
	)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

// CandidateFeed — vagas prematchadas aguardando decisão do candidato.
func (h *MatchHandler) CandidateFeed(c *gin.Context) {
	cards, err := h.svc.CandidateFeed(c.Request.Context(), c.GetString("user_id"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, cards)
}

// CandidateDecision — like/skip do candidato sobre uma vaga.
func (h *MatchHandler) CandidateDecision(c *gin.Context) {
	var input decisionInput
	if err := c.ShouldBindJSON(&input); err != nil {
		customerrors.Respond(c, customerrors.ErrBadRequest("invalid request body: "+err.Error()))
		return
	}

	result, err := h.svc.CandidateDecide(
		c.Request.Context(),
		c.GetString("user_id"),
		c.Param("jobId"),
		input.Action,
	)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

// CandidateMatches — matches mútuos do candidato.
func (h *MatchHandler) CandidateMatches(c *gin.Context) {
	cards, err := h.svc.CandidateMatches(c.Request.Context(), c.GetString("user_id"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, cards)
}
