package service

import (
	"testing"

	jobDomain "github.com/job-match/backend/internal/module/job/domain"
	"github.com/job-match/backend/internal/module/match/domain"
	userDomain "github.com/job-match/backend/internal/module/user/domain"
)

func requirement(tech string, minMonths int) jobDomain.JobRequirement {
	return jobDomain.JobRequirement{
		MinMonths:  minMonths,
		Technology: userDomain.Technology{Name: tech},
	}
}

func TestComputeScore(t *testing.T) {
	tests := []struct {
		name         string
		requirements []jobDomain.JobRequirement
		liquid       map[string]float64
		wantScore    int
	}{
		{
			name:         "sem requisitos pontua 100",
			requirements: nil,
			liquid:       map[string]float64{},
			wantScore:    100,
		},
		{
			name: "todos os criterios atendidos",
			requirements: []jobDomain.JobRequirement{
				requirement("Go", 12),
				requirement("PostgreSQL", 6),
			},
			liquid:    map[string]float64{"Go": 24, "PostgreSQL": 6},
			wantScore: 100,
		},
		{
			name: "metade dos criterios atendidos",
			requirements: []jobDomain.JobRequirement{
				requirement("Go", 12),
				requirement("React", 12),
			},
			liquid:    map[string]float64{"Go": 24},
			wantScore: 50,
		},
		{
			name: "nenhum criterio atendido",
			requirements: []jobDomain.JobRequirement{
				requirement("Go", 12),
			},
			liquid:    map[string]float64{"Go": 3},
			wantScore: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			score, checks := computeScore(tt.requirements, tt.liquid)
			if score != tt.wantScore {
				t.Errorf("computeScore() = %d, want %d", score, tt.wantScore)
			}
			if len(tt.requirements) > 0 && len(checks) != len(tt.requirements) {
				t.Errorf("len(checks) = %d, want %d", len(checks), len(tt.requirements))
			}
		})
	}
}

func TestResolveStatus(t *testing.T) {
	svc := &MatchService{}

	tests := []struct {
		name            string
		companyAction   string
		candidateAction string
		wantStatus      string
	}{
		{"ambos pendentes", domain.ActionPending, domain.ActionPending, domain.StatusPrematched},
		{"apenas empresa curtiu", domain.ActionLiked, domain.ActionPending, domain.StatusPrematched},
		{"apenas candidato curtiu", domain.ActionPending, domain.ActionLiked, domain.StatusPrematched},
		{"interesse mutuo vira match", domain.ActionLiked, domain.ActionLiked, domain.StatusMatched},
		{"empresa descartou", domain.ActionSkipped, domain.ActionLiked, domain.StatusRejected},
		{"candidato descartou", domain.ActionLiked, domain.ActionSkipped, domain.StatusRejected},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			match := &domain.JobMatch{
				CompanyAction:   tt.companyAction,
				CandidateAction: tt.candidateAction,
			}
			svc.resolveStatus(match)
			if match.Status != tt.wantStatus {
				t.Errorf("resolveStatus() status = %s, want %s", match.Status, tt.wantStatus)
			}
		})
	}
}
