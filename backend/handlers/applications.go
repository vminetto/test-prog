package handlers

import (
	"net/http"
	"time"

	"bussola/backend/database"
	"bussola/backend/models"

	"github.com/gin-gonic/gin"
)

type applyInput struct {
	JobID uint `json:"job_id" binding:"required"`
}

type applicationResponse struct {
	ID        uint      `json:"id"`
	JobID     uint      `json:"job_id"`
	JobTitle  string    `json:"job_title"`
	AppliedAt time.Time `json:"applied_at"`
}

func Apply(c *gin.Context) {
	var input applyInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.MustGet("user_id").(uint)

	// Verifica se já se candidatou
	var existing models.Application
	if result := database.DB.Where("user_id = ? AND job_id = ?", userID, input.JobID).First(&existing); result.Error == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "você já se candidatou a esta vaga"})
		return
	}

	app := models.Application{
		UserID: userID,
		JobID:  input.JobID,
	}

	if result := database.DB.Create(&app); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao criar candidatura"})
		return
	}

	c.JSON(http.StatusCreated, app)
}

func MyApplications(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)

	var results []applicationResponse
	database.DB.
		Table("applications").
		Select("applications.id, applications.job_id, jobs.title as job_title, applications.applied_at").
		Joins("JOIN jobs ON jobs.id = applications.job_id").
		Where("applications.user_id = ?", userID).
		Order("applications.applied_at desc").
		Scan(&results)

	c.JSON(http.StatusOK, results)
}
