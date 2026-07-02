package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/job-match/backend/internal/module/job/service"
	"github.com/job-match/backend/pkg/customerrors"
)

type JobHandler struct {
	svc *service.JobService
}

func NewJobHandler(svc *service.JobService) *JobHandler {
	return &JobHandler{svc: svc}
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

func (h *JobHandler) Create(c *gin.Context) {
	userID := c.GetString("user_id")

	var input service.JobInput
	if err := c.ShouldBindJSON(&input); err != nil {
		customerrors.Respond(c, customerrors.ErrBadRequest("invalid request body: "+err.Error()))
		return
	}

	job, err := h.svc.Create(c.Request.Context(), userID, input)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, job)
}

func (h *JobHandler) List(c *gin.Context) {
	jobs, err := h.svc.List(c.Request.Context(), c.GetString("user_id"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, jobs)
}

func (h *JobHandler) Get(c *gin.Context) {
	job, err := h.svc.Get(c.Request.Context(), c.GetString("user_id"), c.Param("id"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, job)
}

func (h *JobHandler) Update(c *gin.Context) {
	var input service.JobInput
	if err := c.ShouldBindJSON(&input); err != nil {
		customerrors.Respond(c, customerrors.ErrBadRequest("invalid request body: "+err.Error()))
		return
	}

	job, err := h.svc.Update(c.Request.Context(), c.GetString("user_id"), c.Param("id"), input)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, job)
}

func (h *JobHandler) Publish(c *gin.Context) {
	job, err := h.svc.Publish(c.Request.Context(), c.GetString("user_id"), c.Param("id"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, job)
}

func (h *JobHandler) Close(c *gin.Context) {
	job, err := h.svc.Close(c.Request.Context(), c.GetString("user_id"), c.Param("id"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, job)
}
