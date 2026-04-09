package httpapi

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/KUMAKO55229/test-prog/backend/internal/usecase"
)

// Handlers adapta HTTP (Gin) aos casos de uso; sem regra de negócio.
type Handlers struct {
	Auth        *usecase.Auth
	Jobs        *usecase.Jobs
	Candidacies *usecase.Candidacies
}

func NewHandlers(auth *usecase.Auth, jobs *usecase.Jobs, cand *usecase.Candidacies) *Handlers {
	return &Handlers{Auth: auth, Jobs: jobs, Candidacies: cand}
}

type registerBody struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type loginBody struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type jobBody struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description"`
}

func (h *Handlers) Register(c *gin.Context) {
	var body registerBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "email e senha válidos são obrigatórios (mín. 6 caracteres)"})
		return
	}
	sess, err := h.Auth.Register(c.Request.Context(), usecase.RegisterInput{
		Email: body.Email, Password: body.Password,
	})
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"token": sess.Token, "user": gin.H{"id": sess.User.ID, "email": sess.User.Email}})
}

func (h *Handlers) Login(c *gin.Context) {
	var body loginBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "email e senha são obrigatórios"})
		return
	}
	sess, err := h.Auth.Login(c.Request.Context(), usecase.LoginInput{
		Email: body.Email, Password: body.Password,
	})
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"token": sess.Token, "user": gin.H{"id": sess.User.ID, "email": sess.User.Email}})
}

func (h *Handlers) Me(c *gin.Context) {
	uid, _ := c.Get("userID")
	email, _ := c.Get("email")
	c.JSON(http.StatusOK, gin.H{"id": uid, "email": email})
}

func (h *Handlers) CreateJob(c *gin.Context) {
	var body jobBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "título é obrigatório"})
		return
	}
	uid := c.MustGet("userID").(uint)
	job, err := h.Jobs.Create(c.Request.Context(), usecase.CreateJobInput{
		OwnerID: uid, Title: body.Title, Description: body.Description,
	})
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, jobToDTO(*job))
}

func (h *Handlers) ListJobs(c *gin.Context) {
	q := c.Query("q")
	jobs, err := h.Jobs.Search(c.Request.Context(), usecase.SearchJobsInput{Query: q})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao listar vagas"})
		return
	}
	c.JSON(http.StatusOK, jobsToDTO(jobs))
}

func (h *Handlers) MyJobs(c *gin.Context) {
	uid := c.MustGet("userID").(uint)
	jobs, err := h.Jobs.ListMine(c.Request.Context(), usecase.ListMyJobsInput{OwnerID: uid})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao listar suas vagas"})
		return
	}
	c.JSON(http.StatusOK, jobsToDTO(jobs))
}

func (h *Handlers) Apply(c *gin.Context) {
	uid := c.MustGet("userID").(uint)
	id64, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de vaga inválido"})
		return
	}
	app, err := h.Candidacies.Apply(c.Request.Context(), usecase.ApplyInput{
		UserID: uid, JobID: uint(id64),
	})
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, applicationToDTO(*app))
}

func (h *Handlers) MyApplications(c *gin.Context) {
	uid := c.MustGet("userID").(uint)
	apps, err := h.Candidacies.ListMine(c.Request.Context(), usecase.ListMyApplicationsInput{UserID: uid})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao listar candidaturas"})
		return
	}
	c.JSON(http.StatusOK, applicationsToDTO(apps))
}
