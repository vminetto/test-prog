package routes

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/vminetto/test-prog/backend/controllers"
	"github.com/vminetto/test-prog/backend/middleware"
	"github.com/vminetto/test-prog/backend/models"
)

func SetupRoutes(r *gin.Engine) {
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	api := r.Group("/api")

	// ── Rotas públicas ──────────────────────────────────────
	auth := api.Group("/auth")
	{
		auth.POST("/register", controllers.Register)
		auth.POST("/login", controllers.Login)
	}

	// ── Rotas protegidas (qualquer perfil autenticado) ───────
	protected := api.Group("/")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("auth/me", controllers.Me)
		protected.GET("profile", controllers.GetProfile)
		protected.PUT("profile", controllers.UpdateProfile)

		// Leitura de vagas — todos podem ver
		protected.GET("jobs", controllers.ListJobs)
		protected.GET("jobs/:id", controllers.GetJob)
	}

	// ── Rotas de Admin ──────────────────────────────────────
	admin := api.Group("/admin")
	admin.Use(middleware.AuthMiddleware())
	admin.Use(middleware.RequireRole(models.RoleAdmin))
	{
		admin.GET("/users", controllers.AdminListUsers)
		admin.PUT("/users/:id", controllers.AdminUpdateUser)
	}

	// ── Rotas de Empresa ────────────────────────────────────
	company := api.Group("/")
	company.Use(middleware.AuthMiddleware())
	company.Use(middleware.RequireRole(models.RoleCompany))
	{
		company.POST("jobs", controllers.CreateJob)
		company.PUT("jobs/:id", controllers.UpdateJob)
		company.DELETE("jobs/:id", controllers.DeleteJob)
		company.GET("my-jobs", controllers.GetMyJobs)
		company.GET("jobs/:id/applications", controllers.GetJobApplications)
		company.PATCH("applications/:id/status", controllers.UpdateApplicationStatus)
	}

	// ── Rotas de Profissional ───────────────────────────────
	professional := api.Group("/")
	professional.Use(middleware.AuthMiddleware())
	professional.Use(middleware.RequireRole(models.RoleProfessional))
	{
		professional.POST("jobs/:id/apply", controllers.ApplyToJob)
		professional.GET("my-applications", controllers.GetMyApplications)
		professional.PUT("my-applications/:id", controllers.UpdateApplication)
		professional.DELETE("my-applications/:id", controllers.DeleteApplication)
	}
}
