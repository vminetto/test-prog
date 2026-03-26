package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/vminetto/test-prog/backend/config"
	"github.com/vminetto/test-prog/backend/models"
)

type JobInput struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description" binding:"required"`
	Company     string `json:"company" binding:"required"`
	Location    string `json:"location"`
	Salary      string `json:"salary"`
}

func CreateJob(c *gin.Context) {
	var input JobInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, _ := c.Get("userID")

	job := models.Job{
		Title:       input.Title,
		Description: input.Description,
		Company:     input.Company,
		Location:    input.Location,
		Salary:      input.Salary,
		UserID:      userID.(uint),
	}

	if result := config.DB.Create(&job); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao criar vaga"})
		return
	}

	config.DB.Preload("User").First(&job, job.ID)
	c.JSON(http.StatusCreated, job)
}

func ListJobs(c *gin.Context) {
	var jobs []models.Job
	search := c.Query("search")

	query := config.DB.Preload("User")

	if search != "" {
		pattern := "%" + search + "%"
		query = query.Where(
			"LOWER(title) LIKE LOWER(?) OR LOWER(description) LIKE LOWER(?) OR LOWER(company) LIKE LOWER(?) OR LOWER(location) LIKE LOWER(?)",
			pattern, pattern, pattern, pattern,
		)
	}

	if result := query.Order("created_at DESC").Find(&jobs); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao buscar vagas"})
		return
	}

	c.JSON(http.StatusOK, jobs)
}

func GetJob(c *gin.Context) {
	id := c.Param("id")
	var job models.Job

	if result := config.DB.Preload("User").First(&job, id); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Vaga não encontrada"})
		return
	}

	c.JSON(http.StatusOK, job)
}

func GetMyJobs(c *gin.Context) {
	userID, _ := c.Get("userID")
	var jobs []models.Job

	if result := config.DB.Where("user_id = ?", userID).Order("created_at DESC").Find(&jobs); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao buscar suas vagas"})
		return
	}

	c.JSON(http.StatusOK, jobs)
}

func UpdateJob(c *gin.Context) {
	id := c.Param("id")
	userID, _ := c.Get("userID")

	var job models.Job
	if result := config.DB.Where("id = ? AND user_id = ?", id, userID).First(&job); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Vaga não encontrada ou sem permissão"})
		return
	}

	var input JobInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	job.Title = input.Title
	job.Description = input.Description
	job.Company = input.Company
	job.Location = input.Location
	job.Salary = input.Salary

	if result := config.DB.Save(&job); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao atualizar vaga"})
		return
	}
	c.JSON(http.StatusOK, job)
}

func DeleteJob(c *gin.Context) {
	id := c.Param("id")
	userID, _ := c.Get("userID")

	var job models.Job
	if result := config.DB.Where("id = ? AND user_id = ?", id, userID).First(&job); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Vaga não encontrada ou sem permissão"})
		return
	}

	if result := config.DB.Delete(&job); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao remover vaga"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Vaga removida com sucesso"})
}
