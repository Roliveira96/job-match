package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/job-match/backend/internal/config"
	"github.com/job-match/backend/internal/infra/cache"
	"github.com/job-match/backend/internal/infra/identity"
	"github.com/job-match/backend/internal/infra/messaging"
	"github.com/job-match/backend/internal/infra/storage"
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
	r.Use(gin.Recovery())
	r.Use(cache.CacheControl())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Módulo: User
	repo := userRepo.NewUserRepository(deps.DB)
	svc := userService.NewRegisterService(deps.DB, repo, deps.Keycloak, deps.MinIO, deps.Logger)
	h := userHandler.NewRegisterHandler(svc)

	public := r.Group("/api/v1")
	{
		auth := public.Group("/auth")
		auth.POST("/register", h.Handle)
	}

	return r
}
