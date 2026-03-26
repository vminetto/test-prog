package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"recruitment-api/internal/applications"
	appshandler "recruitment-api/internal/applications/handler"
	appsrepo "recruitment-api/internal/applications/repository"
	appssvc "recruitment-api/internal/applications/service"

	"recruitment-api/internal/auth"
	authhandler "recruitment-api/internal/auth/handler"
	authrepo "recruitment-api/internal/auth/repository"
	authsvc "recruitment-api/internal/auth/service"

	"recruitment-api/internal/jobs"
	jobshandler "recruitment-api/internal/jobs/handler"
	jobsrepo "recruitment-api/internal/jobs/repository"
	jobssvc "recruitment-api/internal/jobs/service"

	"recruitment-api/middleware"
	"recruitment-api/pkg/config"
	"recruitment-api/pkg/database"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})))

	cfg, err := config.Load()
	if err != nil {
		slog.Error("invalid configuration", "error", err)
		os.Exit(1)
	}

	db, err := database.Connect(cfg.DSN)
	if err != nil {
		slog.Error("database connection failed", "error", err)
		os.Exit(1)
	}

	if err := db.AutoMigrate(
		&auth.User{},
		&jobs.Job{},
		&applications.Application{},
	); err != nil {
		slog.Error("auto migrate failed", "error", err)
		os.Exit(1)
	}

	authRepo := authrepo.New(db)
	jobRepo := jobsrepo.New(db)
	appRepo := appsrepo.New(db)

	authService := authsvc.New(authRepo, cfg)
	jobService := jobssvc.New(jobRepo)
	appService := appssvc.New(appRepo, jobRepo)

	authHandler := authhandler.New(authService)
	jobHandler := jobshandler.New(jobService)
	appHandler := appshandler.New(appService)

	gin.SetMode(cfg.GinMode)
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.CORS(cfg.CORSOrigin))

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := r.Group("/api")

	authRoutes := api.Group("/auth")
	{
		authRoutes.POST("/register", authHandler.Register)
		authRoutes.POST("/login", authHandler.Login)
	}

	protected := api.Group("")
	protected.Use(middleware.Auth(cfg.JWTSecret))
	{
		protected.GET("/auth/me", authHandler.Me)

		jobRoutes := protected.Group("/jobs")
		{
			jobRoutes.GET("", jobHandler.List)
			jobRoutes.POST("", jobHandler.Create)
			jobRoutes.GET("/mine", jobHandler.GetMine)
			jobRoutes.GET("/:id", jobHandler.GetByID)
			jobRoutes.PUT("/:id", jobHandler.Update)
			jobRoutes.DELETE("/:id", jobHandler.Delete)
			jobRoutes.POST("/:id/apply", appHandler.Apply)
			jobRoutes.GET("/:id/applications", appHandler.GetByJob)
		}

		appRoutes := protected.Group("/applications")
		{
			appRoutes.GET("/mine", appHandler.GetMine)
		}
	}

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		slog.Info("server starting", "port", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("forced shutdown", "error", err)
	}
	slog.Info("server stopped")
}
