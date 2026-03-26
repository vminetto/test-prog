package controllers_test

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/golang-jwt/jwt/v5"
	"github.com/vminetto/test-prog/backend/config"
	"github.com/vminetto/test-prog/backend/controllers"
	"github.com/vminetto/test-prog/backend/middleware"
	"github.com/vminetto/test-prog/backend/models"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const testSecret = "test_jwt_secret_key"

func setupTestDB(t *testing.T) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	os.Setenv("JWT_SECRET", testSecret)

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("failed to open test database: %v", err)
	}

	if err := db.AutoMigrate(&models.User{}, &models.Job{}, &models.Application{}); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	config.DB = db

	t.Cleanup(func() {
		sqlDB, _ := db.DB()
		sqlDB.Close()
	})
}

func newRouter() *gin.Engine {
	r := gin.New()
	api := r.Group("/api")

	authGroup := api.Group("/auth")
	authGroup.POST("/register", controllers.Register)
	authGroup.POST("/login", controllers.Login)

	protected := api.Group("/")
	protected.Use(middleware.AuthMiddleware())
	protected.GET("auth/me", controllers.Me)
	protected.GET("jobs", controllers.ListJobs)
	protected.GET("jobs/:id", controllers.GetJob)
	protected.POST("jobs", controllers.CreateJob)
	protected.PUT("jobs/:id", controllers.UpdateJob)
	protected.DELETE("jobs/:id", controllers.DeleteJob)
	protected.GET("jobs/:id/applications", controllers.GetJobApplications)
	protected.POST("jobs/:id/apply", controllers.ApplyToJob)
	protected.GET("my-applications", controllers.GetMyApplications)
	protected.GET("my-jobs", controllers.GetMyJobs)

	return r
}

func makeRequest(router *gin.Engine, method, path string, body interface{}) *httptest.ResponseRecorder {
	var b []byte
	if body != nil {
		b, _ = json.Marshal(body)
	}
	req := httptest.NewRequest(method, path, bytes.NewBuffer(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

func makeAuthRequest(router *gin.Engine, method, path string, body interface{}, token string) *httptest.ResponseRecorder {
	var b []byte
	if body != nil {
		b, _ = json.Marshal(body)
	}
	req := httptest.NewRequest(method, path, bytes.NewBuffer(b))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

func genToken(userID uint) string {
	claims := jwt.MapClaims{
		"user_id": float64(userID),
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
		"iat":     time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	str, _ := token.SignedString([]byte(testSecret))
	return str
}

func createUser(t *testing.T, email, password string) models.User {
	t.Helper()
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	u := models.User{Email: email, Password: string(hash)}
	if err := config.DB.Create(&u).Error; err != nil {
		t.Fatalf("failed to create user: %v", err)
	}
	return u
}

func createJob(t *testing.T, userID uint, title, company string) models.Job {
	t.Helper()
	j := models.Job{
		Title:       title,
		Description: "Test description for " + title,
		Company:     company,
		UserID:      userID,
	}
	if err := config.DB.Create(&j).Error; err != nil {
		t.Fatalf("failed to create job: %v", err)
	}
	return j
}

func decodeJSON(w *httptest.ResponseRecorder) map[string]interface{} {
	var result map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &result)
	return result
}

func decodeJSONSlice(w *httptest.ResponseRecorder) []map[string]interface{} {
	var result []map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &result)
	return result
}
