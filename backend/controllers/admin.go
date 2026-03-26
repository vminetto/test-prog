package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/vminetto/test-prog/backend/config"
	"github.com/vminetto/test-prog/backend/models"
)

func AdminListUsers(c *gin.Context) {
	var users []models.User
	if result := config.DB.Order("created_at DESC").Find(&users); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao buscar usuários"})
		return
	}

	// Retorna lista de respostas sem senha
	result := make([]gin.H, 0, len(users))
	for _, u := range users {
		result = append(result, userResponse(u))
	}
	c.JSON(http.StatusOK, result)
}

type AdminUpdateUserInput struct {
	Name        string          `json:"name" binding:"required"`
	Role        models.UserRole `json:"role" binding:"required"`
	Phone       string          `json:"phone"`
	CompanyName string          `json:"company_name"`
	CNPJ        string          `json:"cnpj"`
	LinkedIn    string          `json:"linkedin"`
}

func AdminUpdateUser(c *gin.Context) {
	id := c.Param("id")
	var user models.User
	if result := config.DB.First(&user, id); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Usuário não encontrado"})
		return
	}

	var input AdminUpdateUserInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user.Name = input.Name
	user.Role = input.Role
	user.Phone = input.Phone
	user.CompanyName = input.CompanyName
	user.Cnpj = input.CNPJ
	user.LinkedIn = input.LinkedIn

	if result := config.DB.Save(&user); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao atualizar usuário"})
		return
	}
	c.JSON(http.StatusOK, userResponse(user))
}
