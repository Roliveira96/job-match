package customerrors

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// ProblemDetail implementa RFC 7807 Problem Details for HTTP APIs.
type ProblemDetail struct {
	Type     string `json:"type"`
	Title    string `json:"title"`
	Status   int    `json:"status"`
	Detail   string `json:"detail"`
	Instance string `json:"instance,omitempty"`
}

func (p *ProblemDetail) Error() string {
	return p.Detail
}

var (
	ErrBadRequest = func(detail string) *ProblemDetail {
		return &ProblemDetail{
			Type:   "https://job-match.dev/errors/bad-request",
			Title:  "Bad Request",
			Status: http.StatusBadRequest,
			Detail: detail,
		}
	}

	ErrConflict = func(detail string) *ProblemDetail {
		return &ProblemDetail{
			Type:   "https://job-match.dev/errors/conflict",
			Title:  "Conflict",
			Status: http.StatusConflict,
			Detail: detail,
		}
	}

	ErrInternal = func(detail string) *ProblemDetail {
		return &ProblemDetail{
			Type:   "https://job-match.dev/errors/internal",
			Title:  "Internal Server Error",
			Status: http.StatusInternalServerError,
			Detail: detail,
		}
	}

	ErrNotFound = func(detail string) *ProblemDetail {
		return &ProblemDetail{
			Type:   "https://job-match.dev/errors/not-found",
			Title:  "Not Found",
			Status: http.StatusNotFound,
			Detail: detail,
		}
	}

	ErrUnauthorized = func(detail string) *ProblemDetail {
		return &ProblemDetail{
			Type:   "https://job-match.dev/errors/unauthorized",
			Title:  "Unauthorized",
			Status: http.StatusUnauthorized,
			Detail: detail,
		}
	}
)

// Respond escreve um ProblemDetail como resposta JSON.
func Respond(c *gin.Context, err *ProblemDetail) {
	c.Header("Content-Type", "application/problem+json")
	c.JSON(err.Status, err)
}
