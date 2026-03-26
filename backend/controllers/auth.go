package controllers

import (
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/vminetto/test-prog/backend/config"
	"github.com/vminetto/test-prog/backend/models"
	"golang.org/x/crypto/bcrypt"
)

type RegisterInput struct {
	Email       string          `json:"email" binding:"required,email"`
	Password    string          `json:"password" binding:"required,min=6"`
	Role        models.UserRole `json:"role" binding:"required"`
	Name        string          `json:"name" binding:"required"`
	Phone       string          `json:"phone"`
	CompanyName string          `json:"company_name"`
	CNPJ        string          `json:"cnpj"`
	LinkedIn    string          `json:"linkedin"`
}

type LoginInput struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func Register(c *gin.Context) {
	var input RegisterInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Apenas company e professional podem se auto-cadastrar
	if input.Role != models.RoleCompany && input.Role != models.RoleProfessional {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Perfil inválido. Use 'company' ou 'professional'"})
		return
	}

	if input.Role == models.RoleCompany && input.CompanyName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Nome da empresa é obrigatório para o perfil Empresa"})
		return
	}

	var existing models.User
	if result := config.DB.Where("email = ?", input.Email).First(&existing); result.Error == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Email já cadastrado"})
		return
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao processar senha"})
		return
	}

	user := models.User{
		Email:       input.Email,
		Password:    string(hashed),
		Role:        input.Role,
		Name:        input.Name,
		Phone:       input.Phone,
		CompanyName: input.CompanyName,
		CNPJ:        input.CNPJ,
		LinkedIn:    input.LinkedIn,
	}

	if result := config.DB.Create(&user); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao criar usuário"})
		return
	}

	token, err := generateToken(user.ID, user.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao gerar token"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"token": token,
		"user":  userResponse(user),
	})
}

func Login(c *gin.Context) {
	var input LoginInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var user models.User
	if result := config.DB.Where("email = ?", input.Email).First(&user); result.Error != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Email ou senha inválidos"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Email ou senha inválidos"})
		return
	}

	token, err := generateToken(user.ID, user.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao gerar token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token": token,
		"user":  userResponse(user),
	})
}

func Me(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Não autorizado"})
		return
	}

	var user models.User
	if result := config.DB.First(&user, userID); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Usuário não encontrado"})
		return
	}
	c.JSON(http.StatusOK, userResponse(user))
}

func userResponse(u models.User) gin.H {
	return gin.H{
		"id":           u.ID,
		"email":        u.Email,
		"role":         u.Role,
		"name":         u.Name,
		"phone":        u.Phone,
		"company_name": u.CompanyName,
		"cnpj":         u.CNPJ,
		"linkedin":     u.LinkedIn,
		"created_at":   u.CreatedAt,
	}
}

func generateToken(userID uint, role models.UserRole) (string, error) {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "default_secret_change_in_production"
	}

	claims := jwt.MapClaims{
		"user_id": userID,
		"role":    string(role),
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
		"iat":     time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}
