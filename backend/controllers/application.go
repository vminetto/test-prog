package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/vminetto/test-prog/backend/config"
	"github.com/vminetto/test-prog/backend/models"
)

type ApplicationInput struct {
	Message string `json:"message"`
}

type UpdateApplicationInput struct {
	Message string `json:"message"`
}

type UpdateApplicationStatusInput struct {
	Status models.ApplicationStatus `json:"status" binding:"required"`
}

func ApplyToJob(c *gin.Context) {
	jobID := c.Param("id")
	userID, _ := c.Get("userID")

	var job models.Job
	if result := config.DB.First(&job, jobID); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Vaga não encontrada"})
		return
	}

	if job.UserID == userID.(uint) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Você não pode se candidatar à sua própria vaga"})
		return
	}

	var existing models.Application
	if result := config.DB.Where("user_id = ? AND job_id = ?", userID, jobID).First(&existing); result.Error == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Você já se candidatou a esta vaga"})
		return
	}

	var input ApplicationInput
	_ = c.ShouldBindJSON(&input)

	application := models.Application{
		UserID:  userID.(uint),
		JobID:   job.ID,
		Status:  models.StatusPending,
		Message: input.Message,
	}

	if result := config.DB.Create(&application); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao realizar candidatura"})
		return
	}

	config.DB.Preload("Job").Preload("Job.User").First(&application, application.ID)
	c.JSON(http.StatusCreated, application)
}

func GetMyApplications(c *gin.Context) {
	userID, _ := c.Get("userID")
	var applications []models.Application

	if result := config.DB.
		Preload("Job").
		Preload("Job.User").
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&applications); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao buscar candidaturas"})
		return
	}

	c.JSON(http.StatusOK, applications)
}

// UpdateApplication permite ao profissional editar a mensagem da candidatura.
func UpdateApplication(c *gin.Context) {
	appID := c.Param("id")
	userID, _ := c.Get("userID")

	var application models.Application
	if result := config.DB.Where("id = ? AND user_id = ?", appID, userID).First(&application); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Candidatura não encontrada"})
		return
	}

	var input UpdateApplicationInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	application.Message = input.Message
	if result := config.DB.Save(&application); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao atualizar candidatura"})
		return
	}

	config.DB.Preload("Job").Preload("Job.User").First(&application, application.ID)
	c.JSON(http.StatusOK, application)
}

// DeleteApplication permite ao profissional cancelar a candidatura.
func DeleteApplication(c *gin.Context) {
	appID := c.Param("id")
	userID, _ := c.Get("userID")

	var application models.Application
	if result := config.DB.Where("id = ? AND user_id = ?", appID, userID).First(&application); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Candidatura não encontrada"})
		return
	}

	if result := config.DB.Delete(&application); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao cancelar candidatura"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Candidatura cancelada com sucesso"})
}

// GetJobApplications retorna candidaturas de uma vaga (somente dono da vaga).
func GetJobApplications(c *gin.Context) {
	jobID := c.Param("id")
	userID, _ := c.Get("userID")

	var job models.Job
	if result := config.DB.Where("id = ? AND user_id = ?", jobID, userID).First(&job); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Vaga não encontrada ou sem permissão"})
		return
	}

	var applications []models.Application
	if result := config.DB.
		Preload("User").
		Where("job_id = ?", jobID).
		Order("created_at DESC").
		Find(&applications); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao buscar candidaturas"})
		return
	}

	c.JSON(http.StatusOK, applications)
}

// UpdateApplicationStatus permite ao dono da vaga atualizar o status de uma candidatura.
func UpdateApplicationStatus(c *gin.Context) {
	appID := c.Param("id")
	userID, _ := c.Get("userID")

	var application models.Application
	if result := config.DB.Preload("Job").First(&application, appID); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Candidatura não encontrada"})
		return
	}

	if application.Job.UserID != userID.(uint) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Sem permissão para atualizar esta candidatura"})
		return
	}

	var input UpdateApplicationStatusInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	application.Status = input.Status
	if result := config.DB.Save(&application); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao atualizar status"})
		return
	}

	config.DB.Preload("Job").Preload("User").First(&application, application.ID)
	c.JSON(http.StatusOK, application)
}
