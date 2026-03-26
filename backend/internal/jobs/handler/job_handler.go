package handler

import (
	"net/http"
	"recruitment-api/internal/jobs"
	"recruitment-api/internal/jobs/dto"
	"recruitment-api/internal/jobs/mapper"
	"recruitment-api/pkg/httputil"
	"recruitment-api/pkg/response"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service jobs.Service
}

func New(service jobs.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Create(c *gin.Context) {
	var req dto.CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	job, err := h.service.Create(httputil.CallerID(c), req)
	if err != nil {
		response.Err(c, err)
		return
	}

	response.Success(c, http.StatusCreated, mapper.ToResponse(*job))
}

func (h *Handler) List(c *gin.Context) {
	search := c.Query("q")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("size", "100"))

	list, total, err := h.service.List(search, page, pageSize)
	if err != nil {
		response.Err(c, err)
		return
	}

	response.Paginated(c, http.StatusOK, mapper.ToResponseList(list), total, page, pageSize)
}

func (h *Handler) GetByID(c *gin.Context) {
	id, err := httputil.ParseID(c, "id")
	if err != nil {
		return
	}

	job, err := h.service.GetByID(id)
	if err != nil {
		response.Err(c, err)
		return
	}

	response.Success(c, http.StatusOK, mapper.ToResponse(*job))
}

func (h *Handler) Update(c *gin.Context) {
	id, err := httputil.ParseID(c, "id")
	if err != nil {
		return
	}

	var req dto.UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	job, err := h.service.Update(httputil.CallerID(c), id, req)
	if err != nil {
		response.Err(c, err)
		return
	}

	response.Success(c, http.StatusOK, mapper.ToResponse(*job))
}

func (h *Handler) Delete(c *gin.Context) {
	id, err := httputil.ParseID(c, "id")
	if err != nil {
		return
	}

	if err := h.service.Delete(httputil.CallerID(c), id); err != nil {
		response.Err(c, err)
		return
	}

	response.Success(c, http.StatusOK, gin.H{"message": "job deleted"})
}

func (h *Handler) GetMine(c *gin.Context) {
	list, err := h.service.GetMine(httputil.CallerID(c))
	if err != nil {
		response.Err(c, err)
		return
	}

	response.Success(c, http.StatusOK, mapper.ToResponseList(list))
}
