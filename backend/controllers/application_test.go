package controllers_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/vminetto/test-prog/backend/config"
	"github.com/vminetto/test-prog/backend/models"
)

func TestApplyToJob(t *testing.T) {
	setupTestDB(t)
	r := newRouter()
	owner := createUser(t, "applyowner@example.com", "senha123")
	applicant := createUser(t, "applicant@example.com", "senha123")
	ownerToken := genToken(owner.ID)
	applicantToken := genToken(applicant.ID)
	job := createJob(t, owner.ID, "Vaga para Candidatura", "ApplyCo")

	t.Run("success with message", func(t *testing.T) {
		body := map[string]string{"message": "Tenho experiência na área"}
		w := makeAuthRequest(r, "POST", fmt.Sprintf("/api/jobs/%d/apply", job.ID), body, applicantToken)
		assert.Equal(t, http.StatusCreated, w.Code)
		resp := decodeJSON(w)
		assert.Equal(t, "pending", resp["status"])
	})

	t.Run("duplicate application", func(t *testing.T) {
		body := map[string]string{"message": "Tentativa duplicada"}
		w := makeAuthRequest(r, "POST", fmt.Sprintf("/api/jobs/%d/apply", job.ID), body, applicantToken)
		assert.Equal(t, http.StatusConflict, w.Code)
	})

	t.Run("owner cannot apply to own job", func(t *testing.T) {
		body := map[string]string{"message": "Candidatura própria"}
		w := makeAuthRequest(r, "POST", fmt.Sprintf("/api/jobs/%d/apply", job.ID), body, ownerToken)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("job not found", func(t *testing.T) {
		body := map[string]string{"message": "Não existe"}
		w := makeAuthRequest(r, "POST", "/api/jobs/99999/apply", body, applicantToken)
		assert.Equal(t, http.StatusNotFound, w.Code)
	})

	t.Run("no auth returns 401", func(t *testing.T) {
		w := makeRequest(r, "POST", fmt.Sprintf("/api/jobs/%d/apply", job.ID), nil)
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}

func TestApplyWithoutMessage(t *testing.T) {
	setupTestDB(t)
	r := newRouter()
	owner := createUser(t, "msgowner@example.com", "senha123")
	applicant := createUser(t, "msgapplicant@example.com", "senha123")
	applicantToken := genToken(applicant.ID)
	job := createJob(t, owner.ID, "Vaga Sem Mensagem", "Co")

	t.Run("success without message", func(t *testing.T) {
		w := makeAuthRequest(r, "POST", fmt.Sprintf("/api/jobs/%d/apply", job.ID), nil, applicantToken)
		assert.Equal(t, http.StatusCreated, w.Code)
	})
}

func TestGetMyApplications(t *testing.T) {
	setupTestDB(t)
	r := newRouter()
	owner := createUser(t, "applistowner@example.com", "senha123")
	user := createUser(t, "applistuser@example.com", "senha123")
	userToken := genToken(user.ID)

	job1 := createJob(t, owner.ID, "Vaga 1", "Co1")
	job2 := createJob(t, owner.ID, "Vaga 2", "Co2")

	config.DB.Create(&models.Application{UserID: user.ID, JobID: job1.ID, Status: models.StatusPending})
	config.DB.Create(&models.Application{UserID: user.ID, JobID: job2.ID, Status: models.StatusReviewed})

	t.Run("returns user applications", func(t *testing.T) {
		w := makeAuthRequest(r, "GET", "/api/my-applications", nil, userToken)
		assert.Equal(t, http.StatusOK, w.Code)
		apps := decodeJSONSlice(w)
		assert.Len(t, apps, 2)
	})

	t.Run("new user has empty applications", func(t *testing.T) {
		newUser := createUser(t, "emptyuser@example.com", "senha123")
		newToken := genToken(newUser.ID)
		w := makeAuthRequest(r, "GET", "/api/my-applications", nil, newToken)
		assert.Equal(t, http.StatusOK, w.Code)
		apps := decodeJSONSlice(w)
		assert.Len(t, apps, 0)
	})

	t.Run("no auth returns 401", func(t *testing.T) {
		w := makeRequest(r, "GET", "/api/my-applications", nil)
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}

func TestGetJobApplications(t *testing.T) {
	setupTestDB(t)
	r := newRouter()
	owner := createUser(t, "jobappsowner@example.com", "senha123")
	other := createUser(t, "jobappsother@example.com", "senha123")
	applicant1 := createUser(t, "cand1@example.com", "senha123")
	applicant2 := createUser(t, "cand2@example.com", "senha123")
	ownerToken := genToken(owner.ID)
	otherToken := genToken(other.ID)

	job := createJob(t, owner.ID, "Vaga com Candidatos", "Co")
	config.DB.Create(&models.Application{UserID: applicant1.ID, JobID: job.ID, Status: models.StatusPending})
	config.DB.Create(&models.Application{UserID: applicant2.ID, JobID: job.ID, Status: models.StatusReviewed})

	t.Run("owner sees all applications", func(t *testing.T) {
		w := makeAuthRequest(r, "GET", fmt.Sprintf("/api/jobs/%d/applications", job.ID), nil, ownerToken)
		assert.Equal(t, http.StatusOK, w.Code)
		apps := decodeJSONSlice(w)
		assert.Len(t, apps, 2)
	})

	t.Run("non-owner cannot see applications", func(t *testing.T) {
		w := makeAuthRequest(r, "GET", fmt.Sprintf("/api/jobs/%d/applications", job.ID), nil, otherToken)
		assert.Equal(t, http.StatusNotFound, w.Code)
	})
}
