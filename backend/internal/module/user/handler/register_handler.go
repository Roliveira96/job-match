package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/job-match/backend/internal/module/user/service"
	"github.com/job-match/backend/pkg/customerrors"
)

const (
	maxAvatarSizeMB = 5
	maxAvatarBytes  = maxAvatarSizeMB << 20
)

type RegisterHandler struct {
	svc *service.RegisterService
}

func NewRegisterHandler(svc *service.RegisterService) *RegisterHandler {
	return &RegisterHandler{svc: svc}
}

type registerRequest struct {
	FirstName string `form:"first_name" binding:"required,min=2,max=100"`
	LastName  string `form:"last_name"  binding:"required,min=2,max=100"`
	Email     string `form:"email"      binding:"required,email"`
	Password  string `form:"password"   binding:"required,min=8"`
}

func (h *RegisterHandler) Handle(c *gin.Context) {
	var req registerRequest
	if err := c.ShouldBind(&req); err != nil {
		_ = c.Error(err)
		customerrors.Respond(c, customerrors.ErrBadRequest(err.Error()))
		return
	}

	var avatarReader interface{ Read([]byte) (int, error) }
	file, header, err := c.Request.FormFile("avatar")
	if err == nil {
		defer file.Close()
		if header.Size > maxAvatarBytes {
			_ = c.Error(errors.New("avatar exceeds 5MB limit"))
			customerrors.Respond(c, customerrors.ErrBadRequest("avatar exceeds 5MB limit"))
			return
		}
		avatarReader = file
	}

	out, err := h.svc.Execute(c.Request.Context(), service.RegisterInput{
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Email:     req.Email,
		Password:  req.Password,
		Avatar:    avatarReader,
	})
	if err != nil {
		_ = c.Error(err)
		// 409 para e-mail duplicado já tratado no Keycloak
		if isDuplicateError(err) {
			customerrors.Respond(c, customerrors.ErrConflict("email already registered"))
			return
		}
		customerrors.Respond(c, customerrors.ErrInternal("registration failed"))
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"id":             out.User.ID,
		"email":          out.User.Email,
		"email_verified": out.User.EmailVerified,
		"avatar_url":     out.User.AvatarURL,
	})
}

func isDuplicateError(err error) bool {
	// Keycloak retorna 409 para emails duplicados; o erro vem encapsulado
	return err != nil && (contains(err.Error(), "409") || contains(err.Error(), "already exists"))
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(s) > 0 && containsStr(s, sub))
}

func containsStr(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
