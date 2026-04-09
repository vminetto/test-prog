// Package server expõe a camada HTTP: middlewares e registro de rotas.
package server

import (
	"github.com/gin-gonic/gin"
	"github.com/KUMAKO55229/test-prog/backend/internal/adapter/httpapi"
	"github.com/KUMAKO55229/test-prog/backend/internal/middleware"
)

// NewRouter monta o engine Gin com CORS, grupo /api e rotas públicas/protegidas.
func NewRouter(h *httpapi.Handlers, jwtSecret string) *gin.Engine {
	r := gin.Default()
	r.Use(corsMiddleware())

	api := r.Group("/api")
	api.POST("/auth/register", h.Register)
	api.POST("/auth/login", h.Login)

	authz := api.Group("")
	authz.Use(middleware.JWT(jwtSecret))
	authz.GET("/me", h.Me)
	authz.POST("/jobs", h.CreateJob)
	authz.GET("/jobs/mine", h.MyJobs)
	authz.GET("/jobs", h.ListJobs)
	authz.POST("/jobs/:id/apply", h.Apply)
	authz.GET("/applications/mine", h.MyApplications)

	return r
}
