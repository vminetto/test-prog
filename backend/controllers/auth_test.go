package controllers_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRegister(t *testing.T) {
	setupTestDB(t)
	r := newRouter()

	t.Run("success", func(t *testing.T) {
		body := map[string]string{"email": "newuser@example.com", "password": "senha123"}
		w := makeRequest(r, "POST", "/api/auth/register", body)
		assert.Equal(t, http.StatusCreated, w.Code)
		resp := decodeJSON(w)
		assert.NotEmpty(t, resp["token"])
		user := resp["user"].(map[string]interface{})
		assert.Equal(t, "newuser@example.com", user["email"])
	})

	t.Run("invalid email format", func(t *testing.T) {
		body := map[string]string{"email": "not-an-email", "password": "senha123"}
		w := makeRequest(r, "POST", "/api/auth/register", body)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("password too short", func(t *testing.T) {
		body := map[string]string{"email": "short@example.com", "password": "123"}
		w := makeRequest(r, "POST", "/api/auth/register", body)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("missing fields", func(t *testing.T) {
		w := makeRequest(r, "POST", "/api/auth/register", map[string]string{})
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("duplicate email", func(t *testing.T) {
		body := map[string]string{"email": "newuser@example.com", "password": "senha123"}
		w := makeRequest(r, "POST", "/api/auth/register", body)
		assert.Equal(t, http.StatusConflict, w.Code)
		resp := decodeJSON(w)
		assert.NotEmpty(t, resp["error"])
	})
}

func TestLogin(t *testing.T) {
	setupTestDB(t)
	r := newRouter()
	createUser(t, "login@example.com", "senha123")

	t.Run("success", func(t *testing.T) {
		body := map[string]string{"email": "login@example.com", "password": "senha123"}
		w := makeRequest(r, "POST", "/api/auth/login", body)
		assert.Equal(t, http.StatusOK, w.Code)
		resp := decodeJSON(w)
		assert.NotEmpty(t, resp["token"])
		user := resp["user"].(map[string]interface{})
		assert.Equal(t, "login@example.com", user["email"])
	})

	t.Run("wrong password", func(t *testing.T) {
		body := map[string]string{"email": "login@example.com", "password": "wrongpass"}
		w := makeRequest(r, "POST", "/api/auth/login", body)
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("user not found", func(t *testing.T) {
		body := map[string]string{"email": "ghost@example.com", "password": "senha123"}
		w := makeRequest(r, "POST", "/api/auth/login", body)
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("missing fields", func(t *testing.T) {
		w := makeRequest(r, "POST", "/api/auth/login", map[string]string{"email": "login@example.com"})
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestMe(t *testing.T) {
	setupTestDB(t)
	r := newRouter()
	user := createUser(t, "me@example.com", "senha123")
	token := genToken(user.ID)

	t.Run("success", func(t *testing.T) {
		w := makeAuthRequest(r, "GET", "/api/auth/me", nil, token)
		assert.Equal(t, http.StatusOK, w.Code)
		resp := decodeJSON(w)
		assert.Equal(t, "me@example.com", resp["email"])
	})

	t.Run("no token returns 401", func(t *testing.T) {
		w := makeRequest(r, "GET", "/api/auth/me", nil)
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("invalid token returns 401", func(t *testing.T) {
		w := makeAuthRequest(r, "GET", "/api/auth/me", nil, "invalid.token.here")
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}
