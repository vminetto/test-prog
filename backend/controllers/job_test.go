package controllers_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCreateJob(t *testing.T) {
	setupTestDB(t)
	r := newRouter()
	user := createUser(t, "jobowner@example.com", "senha123")
	token := genToken(user.ID)

	t.Run("success", func(t *testing.T) {
		body := map[string]string{
			"title":       "Desenvolvedor Go",
			"description": "Vaga para dev Go sênior",
			"company":     "TechCorp",
			"location":    "São Paulo",
			"salary":      "R$ 10.000",
		}
		w := makeAuthRequest(r, "POST", "/api/jobs", body, token)
		assert.Equal(t, http.StatusCreated, w.Code)
		resp := decodeJSON(w)
		assert.Equal(t, "Desenvolvedor Go", resp["title"])
		assert.Equal(t, "TechCorp", resp["company"])
	})

	t.Run("missing required fields", func(t *testing.T) {
		body := map[string]string{"title": "Só título"}
		w := makeAuthRequest(r, "POST", "/api/jobs", body, token)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("no auth returns 401", func(t *testing.T) {
		body := map[string]string{
			"title": "Job", "description": "desc", "company": "Co",
		}
		w := makeRequest(r, "POST", "/api/jobs", body)
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}

func TestListJobs(t *testing.T) {
	setupTestDB(t)
	r := newRouter()
	user := createUser(t, "lister@example.com", "senha123")
	token := genToken(user.ID)
	createJob(t, user.ID, "Backend Engineer", "TechCorp")
	createJob(t, user.ID, "Frontend Developer", "WebCo")
	createJob(t, user.ID, "DevOps Engineer", "CloudCo")

	t.Run("list all jobs", func(t *testing.T) {
		w := makeAuthRequest(r, "GET", "/api/jobs", nil, token)
		assert.Equal(t, http.StatusOK, w.Code)
		jobs := decodeJSONSlice(w)
		assert.Len(t, jobs, 3)
	})

	t.Run("search by title keyword", func(t *testing.T) {
		w := makeAuthRequest(r, "GET", "/api/jobs?search=Backend", nil, token)
		assert.Equal(t, http.StatusOK, w.Code)
		jobs := decodeJSONSlice(w)
		assert.Len(t, jobs, 1)
	})

	t.Run("search by company", func(t *testing.T) {
		w := makeAuthRequest(r, "GET", "/api/jobs?search=WebCo", nil, token)
		assert.Equal(t, http.StatusOK, w.Code)
		jobs := decodeJSONSlice(w)
		assert.Len(t, jobs, 1)
	})

	t.Run("search with no results", func(t *testing.T) {
		w := makeAuthRequest(r, "GET", "/api/jobs?search=XYZNãoExiste", nil, token)
		assert.Equal(t, http.StatusOK, w.Code)
		jobs := decodeJSONSlice(w)
		assert.Len(t, jobs, 0)
	})

	t.Run("no auth returns 401", func(t *testing.T) {
		w := makeRequest(r, "GET", "/api/jobs", nil)
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}

func TestGetJob(t *testing.T) {
	setupTestDB(t)
	r := newRouter()
	user := createUser(t, "getjob@example.com", "senha123")
	token := genToken(user.ID)
	job := createJob(t, user.ID, "Data Scientist", "DataCo")

	t.Run("success", func(t *testing.T) {
		w := makeAuthRequest(r, "GET", fmt.Sprintf("/api/jobs/%d", job.ID), nil, token)
		assert.Equal(t, http.StatusOK, w.Code)
		resp := decodeJSON(w)
		assert.Equal(t, "Data Scientist", resp["title"])
	})

	t.Run("not found", func(t *testing.T) {
		w := makeAuthRequest(r, "GET", "/api/jobs/99999", nil, token)
		assert.Equal(t, http.StatusNotFound, w.Code)
	})
}

func TestGetMyJobs(t *testing.T) {
	setupTestDB(t)
	r := newRouter()
	user1 := createUser(t, "myjobs@example.com", "senha123")
	user2 := createUser(t, "other@example.com", "senha123")
	token1 := genToken(user1.ID)
	createJob(t, user1.ID, "Minha Vaga 1", "MinhaCo")
	createJob(t, user1.ID, "Minha Vaga 2", "MinhaCo")
	createJob(t, user2.ID, "Vaga Outro", "OtherCo")

	t.Run("only returns own jobs", func(t *testing.T) {
		w := makeAuthRequest(r, "GET", "/api/my-jobs", nil, token1)
		assert.Equal(t, http.StatusOK, w.Code)
		jobs := decodeJSONSlice(w)
		assert.Len(t, jobs, 2)
	})

	t.Run("empty when no jobs", func(t *testing.T) {
		token2 := genToken(user2.ID)
		// user2 has 1 job
		w := makeAuthRequest(r, "GET", "/api/my-jobs", nil, token2)
		assert.Equal(t, http.StatusOK, w.Code)
		jobs := decodeJSONSlice(w)
		assert.Len(t, jobs, 1)
	})
}

func TestUpdateJob(t *testing.T) {
	setupTestDB(t)
	r := newRouter()
	owner := createUser(t, "owner@example.com", "senha123")
	other := createUser(t, "notowner@example.com", "senha123")
	ownerToken := genToken(owner.ID)
	otherToken := genToken(other.ID)
	job := createJob(t, owner.ID, "Título Original", "EmpresaOriginal")

	t.Run("owner can update", func(t *testing.T) {
		body := map[string]string{
			"title":       "Título Atualizado",
			"description": "Nova descrição",
			"company":     "Nova Empresa",
		}
		w := makeAuthRequest(r, "PUT", fmt.Sprintf("/api/jobs/%d", job.ID), body, ownerToken)
		assert.Equal(t, http.StatusOK, w.Code)
		resp := decodeJSON(w)
		assert.Equal(t, "Título Atualizado", resp["title"])
	})

	t.Run("non-owner cannot update", func(t *testing.T) {
		body := map[string]string{
			"title": "Invasão", "description": "hack", "company": "h",
		}
		w := makeAuthRequest(r, "PUT", fmt.Sprintf("/api/jobs/%d", job.ID), body, otherToken)
		assert.Equal(t, http.StatusNotFound, w.Code)
	})

	t.Run("missing required fields", func(t *testing.T) {
		body := map[string]string{"title": "Só título"}
		w := makeAuthRequest(r, "PUT", fmt.Sprintf("/api/jobs/%d", job.ID), body, ownerToken)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestDeleteJob(t *testing.T) {
	setupTestDB(t)
	r := newRouter()
	owner := createUser(t, "delowner@example.com", "senha123")
	other := createUser(t, "delother@example.com", "senha123")
	ownerToken := genToken(owner.ID)
	otherToken := genToken(other.ID)
	job := createJob(t, owner.ID, "Vaga para Deletar", "DeleteCo")

	t.Run("non-owner cannot delete", func(t *testing.T) {
		w := makeAuthRequest(r, "DELETE", fmt.Sprintf("/api/jobs/%d", job.ID), nil, otherToken)
		assert.Equal(t, http.StatusNotFound, w.Code)
	})

	t.Run("owner can delete", func(t *testing.T) {
		w := makeAuthRequest(r, "DELETE", fmt.Sprintf("/api/jobs/%d", job.ID), nil, ownerToken)
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("job not found after delete", func(t *testing.T) {
		w := makeAuthRequest(r, "GET", fmt.Sprintf("/api/jobs/%d", job.ID), nil, ownerToken)
		assert.Equal(t, http.StatusNotFound, w.Code)
	})
}
