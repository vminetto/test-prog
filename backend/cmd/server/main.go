package main

import (
	"log"
	"time"

	"github.com/KUMAKO55229/test-prog/backend/internal/adapter/httpapi"
	"github.com/KUMAKO55229/test-prog/backend/internal/adapter/persistence"
	"github.com/KUMAKO55229/test-prog/backend/internal/adapter/security"
	"github.com/KUMAKO55229/test-prog/backend/internal/config"
	"github.com/KUMAKO55229/test-prog/backend/internal/database"
	"github.com/KUMAKO55229/test-prog/backend/internal/server"
	"github.com/KUMAKO55229/test-prog/backend/internal/usecase"
)

func main() {
	cfg := config.Load()

	db, err := database.Open(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("falha ao conectar ao banco: ", err)
	}
	if err := database.Migrate(db); err != nil {
		log.Fatal("falha na migração: ", err)
	}

	userRepo := persistence.NewUserRepository(db)
	jobRepo := persistence.NewJobRepository(db)
	appRepo := persistence.NewJobApplicationRepository(db)

	hasher := security.NewBcryptHasher()
	tokens := security.NewJWTIssuer(cfg.JWTSecret, 7*24*time.Hour)

	authUC := usecase.NewAuth(userRepo, hasher, tokens)
	jobsUC := usecase.NewJobs(jobRepo)
	candUC := usecase.NewCandidacies(jobRepo, appRepo)

	h := httpapi.NewHandlers(authUC, jobsUC, candUC)
	r := server.NewRouter(h, cfg.JWTSecret)

	addr := ":" + cfg.Port
	log.Println("servidor em http://localhost" + addr)
	if err := r.Run(addr); err != nil {
		log.Fatal(err)
	}
}
