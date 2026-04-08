package handlers

import (
	"net/http"

	"bussola/backend/database"
	"bussola/backend/models"

	"github.com/gin-gonic/gin"
)

type jobInput struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description"`
}

func CreateJob(c *gin.Context) {
	var input jobInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.MustGet("user_id").(uint)
	job := models.Job{
		Title:       input.Title,
		Description: input.Description,
		UserID:      userID,
	}

	if result := database.DB.Create(&job); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao criar vaga"})
		return
	}

	c.JSON(http.StatusCreated, job)
}

func ListJobs(c *gin.Context) {
	search := c.Query("search")
	var jobs []models.Job

	query := database.DB.Order("created_at desc")
	if search != "" {
		like := "%" + search + "%"
		query = query.Where("title ILIKE ? OR description ILIKE ?", like, like)
	}

	query.Find(&jobs)
	c.JSON(http.StatusOK, jobs)
}

func MyJobs(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)
	var jobs []models.Job
	database.DB.Where("user_id = ?", userID).Order("created_at desc").Find(&jobs)
	c.JSON(http.StatusOK, jobs)
}
