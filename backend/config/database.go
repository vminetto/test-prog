package config

import (
	"fmt"
	"log"
	"os"

	"github.com/vminetto/test-prog/backend/models"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable TimeZone=America/Sao_Paulo",
		host, port, user, password, dbname,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Falha ao conectar no banco de dados:", err)
	}

	err = db.AutoMigrate(&models.User{}, &models.Job{}, &models.Application{})
	if err != nil {
		log.Fatal("Falha ao realizar migrations:", err)
	}

	DB = db
	log.Println("Banco de dados conectado e migrations executadas com sucesso!")
}

func SeedAdmin() {
	var count int64
	DB.Model(&models.User{}).Where("role = ?", models.RoleAdmin).Count(&count)
	if count > 0 {
		return
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	if err != nil {
		log.Println("Erro ao criar admin padrão:", err)
		return
	}

	admin := models.User{
		Email:    "admin@recrutamento.com",
		Password: string(hashed),
		Role:     models.RoleAdmin,
		Name:     "Administrador",
	}
	if result := DB.Create(&admin); result.Error != nil {
		log.Println("Erro ao criar admin padrão:", result.Error)
		return
	}
	log.Println("Admin padrão criado — email: admin@recrutamento.com / senha: admin123")
}
