package transport

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/notweuz/tegami-server/internal/config"
	authMod "github.com/notweuz/tegami-server/internal/modules/auth"
	hashMod "github.com/notweuz/tegami-server/internal/modules/hash"
	healthMod "github.com/notweuz/tegami-server/internal/modules/health"
	jwtMod "github.com/notweuz/tegami-server/internal/modules/jwt"
	userMod "github.com/notweuz/tegami-server/internal/modules/user"
	"github.com/notweuz/tegami-server/internal/platform/database"
	"github.com/notweuz/tegami-server/internal/transport/http/auth"
	"github.com/notweuz/tegami-server/internal/transport/http/health"
	"github.com/notweuz/tegami-server/internal/transport/http/middleware"
	"github.com/notweuz/tegami-server/internal/transport/http/user"
	"github.com/notweuz/tegami-server/internal/validator"

	_ "github.com/notweuz/tegami-server/docs"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type server struct {
	gin *gin.Engine
	srv *http.Server
}

func New(cfg *config.Config) (*server, error) {
	db, err := database.Setup(cfg)
	if err != nil {
		log.Error().Err(err).Msg("failed to start database!")
		return nil, err
	}

	validator.Register()
	gin.SetMode(cfg.GinMode)

	baseDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("router db get: %w", err)
	}

	userRepo := userMod.NewRepository(db)

	userSVC := userMod.NewService(userRepo)
	hashSVC := hashMod.NewService(cfg)
	jwtSVC := jwtMod.NewService(cfg)
	healthSVC := healthMod.NewService(baseDB)
	authSVC := authMod.NewService(hashSVC, jwtSVC, userSVC)

	healthHandler := health.NewHandler(healthSVC)
	authHandler := auth.NewHandler(authSVC)
	userHandler := user.NewHandler(userSVC)

	r := gin.New()

	r.Use(
		middleware.Logger(),
		gin.CustomRecovery(middleware.Recovery()),
		cors.Default(),
		middleware.Error(),
	)

	r.HandleMethodNotAllowed = true
	r.NoRoute(middleware.NoRoute())
	r.NoMethod(middleware.NoMethod())

	if cfg.ExposeSwagger {
		log.Info().Msg("expose swagger is enabled, creating swagger endpoint")
		r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}

	log.Info().Msg("registering routers")
	api := r.Group("/api/v1")

	api.GET("/health", healthHandler.GetInfo)

	authG := api.Group("/auth")
	{
		authG.POST("/register", authHandler.Register)
		authG.POST("/login", authHandler.Login)
	}

	userG := api.Group("/users", middleware.Auth(jwtSVC))
	{
		userG.PATCH("/me", userHandler.UpdateMe)
		userG.GET("/me", userHandler.GetMe)
		userG.GET("/:id", userHandler.GetByID)
		userG.GET("/", userHandler.GetAll)
	}

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.AppPort),
		Handler: r.Handler(),
	}

	return &server{
		srv: srv,
		gin: r,
	}, nil
}

func (s *server) Start() {
	go func() {
		log.Info().Msg("starting server")
		if err := s.srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error().Err(err).Msg("failed to start server")
		}
	}()
}

func (s *server) Shutdown() {
	log.Info().Msg("shutting down server")
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := s.srv.Shutdown(ctx); err != nil {
		log.Error().Err(err).Msg("failed to gracefully shutdown server")
		return
	}
	log.Info().Msg("server successful graceful shutdown")
}
