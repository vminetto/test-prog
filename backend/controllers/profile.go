package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/vminetto/test-prog/backend/config"
	"github.com/vminetto/test-prog/backend/models"
)

type UpdateProfileInput struct {
	Name        string `json:"name" binding:"required"`
	Phone       string `json:"phone"`
	CompanyName string `json:"company_name"`
	CNPJ        string `json:"cnpj"`
	LinkedIn    string `json:"linkedin"`
}

func GetProfile(c *gin.Context) {
	userID, _ := c.Get("userID")
	var user models.User
	if result := config.DB.First(&user, userID); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Usuário não encontrado"})
		return
	}
	c.JSON(http.StatusOK, userResponse(user))
}

func UpdateProfile(c *gin.Context) {
	userID, _ := c.Get("userID")
	var user models.User
	if result := config.DB.First(&user, userID); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Usuário não encontrado"})
		return
	}

	var input UpdateProfileInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user.Name = input.Name
	user.Phone = input.Phone
	user.CompanyName = input.CompanyName
	user.Cnpj = input.CNPJ
	user.LinkedIn = input.LinkedIn

	if result := config.DB.Save(&user); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao atualizar perfil"})
		return
	}
	c.JSON(http.StatusOK, userResponse(user))
}
