package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/job-match/backend/internal/config"
	"github.com/job-match/backend/internal/infra/cache"
	"github.com/job-match/backend/internal/infra/identity"
	"github.com/job-match/backend/internal/infra/messaging"
	"github.com/job-match/backend/internal/infra/storage"
	companyHandler "github.com/job-match/backend/internal/module/company/handler"
	companyRepo "github.com/job-match/backend/internal/module/company/repository"
	companyService "github.com/job-match/backend/internal/module/company/service"
	jobHandler "github.com/job-match/backend/internal/module/job/handler"
	jobRepo "github.com/job-match/backend/internal/module/job/repository"
	jobService "github.com/job-match/backend/internal/module/job/service"
	matchHandler "github.com/job-match/backend/internal/module/match/handler"
	matchRepo "github.com/job-match/backend/internal/module/match/repository"
	matchService "github.com/job-match/backend/internal/module/match/service"
	userHandler "github.com/job-match/backend/internal/module/user/handler"
	userRepo "github.com/job-match/backend/internal/module/user/repository"
	userService "github.com/job-match/backend/internal/module/user/service"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type Deps struct {
	Config   *config.Config
	DB       *gorm.DB
	Redis    *redis.Client
	NATS     *messaging.Client
	MinIO    *storage.MinIOClient
	Keycloak *identity.KeycloakClient
	Logger   *zap.Logger
}

func New(deps Deps) *gin.Engine {
	if deps.Config.Server.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(ZapLogger(deps.Logger))
	r.Use(gin.Recovery())
	r.Use(cache.CacheControl())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Módulo: User
	repo := userRepo.NewUserRepository(deps.DB)
	verificationRepo := userRepo.NewEmailVerificationRepository(deps.DB)
	registerSvc := userService.NewRegisterService(deps.DB, repo, verificationRepo, deps.Keycloak, deps.MinIO, deps.NATS, deps.Logger)
	registerH := userHandler.NewRegisterHandler(registerSvc)

	authSvc := userService.NewAuthService(repo, deps.Keycloak, deps.Logger)
	authH := userHandler.NewAuthHandler(authSvc, deps.Config.Server.Env)

	verificationSvc := userService.NewVerificationService(deps.DB, repo, verificationRepo, deps.Keycloak, deps.NATS, deps.Logger)
	verificationH := userHandler.NewVerificationHandler(verificationSvc)

	profileRepo := userRepo.NewProfileRepository(deps.DB)
	profileSvc := userService.NewProfileService(deps.DB, profileRepo, deps.Redis, deps.Logger)
	profileH := userHandler.NewProfileHandler(profileSvc, profileRepo)

	// Módulo: Company
	compRepo := companyRepo.NewCompanyRepository(deps.DB)
	compSvc := companyService.NewCompanyService(compRepo, deps.Logger)
	compH := companyHandler.NewCompanyHandler(compSvc)

	// Módulo: Job + Match (o MatchService é o screener acionado na publicação)
	jRepo := jobRepo.NewJobRepository(deps.DB)
	mRepo := matchRepo.NewMatchRepository(deps.DB)
	mSvc := matchService.NewMatchService(mRepo, jRepo, compRepo, repo, profileRepo, profileSvc, deps.NATS, deps.Logger)
	mH := matchHandler.NewMatchHandler(mSvc)
	jSvc := jobService.NewJobService(deps.DB, jRepo, compRepo, profileRepo, mSvc, deps.Logger)
	jH := jobHandler.NewJobHandler(jSvc)

	public := r.Group("/api/v1")
	{
		auth := public.Group("/auth")
		auth.POST("/register", registerH.Handle)
		auth.POST("/login", authH.Login)
		auth.POST("/logout", authH.Logout)
		auth.POST("/verify-email", verificationH.Verify)
		auth.POST("/verify-email/resend", verificationH.Resend)
	}

	// Protected routes using AuthMiddleware
	protected := r.Group("/api/v1")
	protected.Use(AuthMiddleware(repo))
	{
		protected.GET("/auth/me", authH.Me)
		protected.GET("/profile", profileH.Get)
		protected.PUT("/profile", profileH.Update)

		// Empresa do usuário autenticado
		protected.POST("/company", compH.Create)
		protected.GET("/company", compH.GetMine)
		protected.PUT("/company", compH.Update)

		// Vagas da empresa
		protected.POST("/company/jobs", jH.Create)
		protected.GET("/company/jobs", jH.List)
		protected.GET("/company/jobs/:id", jH.Get)
		protected.PUT("/company/jobs/:id", jH.Update)
		protected.POST("/company/jobs/:id/publish", jH.Publish)
		protected.POST("/company/jobs/:id/close", jH.Close)

		// Funil da vaga (lado da empresa)
		protected.GET("/company/jobs/:id/queue", mH.Queue)
		protected.GET("/company/jobs/:id/funnel", mH.Funnel)
		protected.POST("/company/jobs/:id/candidates/:userId/decision", mH.CompanyDecision)

		// Funil do candidato
		protected.GET("/matches/feed", mH.CandidateFeed)
		protected.GET("/matches", mH.CandidateMatches)
		protected.POST("/matches/:jobId/decision", mH.CandidateDecision)
	}

	return r
}
