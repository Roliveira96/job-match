package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/job-match/backend/internal/module/user/service"
	"github.com/job-match/backend/pkg/customerrors"
)

type VerificationHandler struct {
	svc *service.VerificationService
}

func NewVerificationHandler(svc *service.VerificationService) *VerificationHandler {
	return &VerificationHandler{svc: svc}
}

type verifyEmailRequest struct {
	Token string `json:"token" binding:"required,uuid"`
}

func (h *VerificationHandler) Verify(c *gin.Context) {
	var req verifyEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		customerrors.Respond(c, customerrors.ErrBadRequest("token inválido ou expirado"))
		return
	}

	if err := h.svc.Verify(c.Request.Context(), req.Token); err != nil {
		_ = c.Error(err)
		if errors.Is(err, service.ErrTokenInvalid) {
			customerrors.Respond(c, customerrors.ErrBadRequest("token inválido ou expirado"))
			return
		}
		customerrors.Respond(c, customerrors.ErrInternal("falha ao verificar e-mail"))
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "E-mail verificado com sucesso!"})
}

type resendVerificationRequest struct {
	Email string `json:"email" binding:"required,email"`
}

func (h *VerificationHandler) Resend(c *gin.Context) {
	var req resendVerificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		customerrors.Respond(c, customerrors.ErrBadRequest("e-mail inválido"))
		return
	}

	if err := h.svc.Resend(c.Request.Context(), req.Email); err != nil {
		_ = c.Error(err)
		switch {
		case errors.Is(err, service.ErrUserNotFound):
			customerrors.Respond(c, customerrors.ErrNotFound("usuário não localizado"))
		case errors.Is(err, service.ErrAlreadyVerified):
			customerrors.Respond(c, customerrors.ErrBadRequest("este e-mail já foi verificado"))
		default:
			customerrors.Respond(c, customerrors.ErrInternal("falha ao reenviar e-mail de verificação"))
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Novo link de ativação enviado."})
}
