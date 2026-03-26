package handler

import (
	"net/http"
	"recruitment-api/internal/applications"
	"recruitment-api/internal/applications/dto"
	"recruitment-api/internal/applications/mapper"
	"recruitment-api/pkg/httputil"
	"recruitment-api/pkg/response"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service applications.Service
}

func New(service applications.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Apply(c *gin.Context) {
	jobID, err := httputil.ParseID(c, "id")
	if err != nil {
		return
	}

	var req dto.ApplyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	app, err := h.service.Apply(httputil.CallerID(c), jobID, req)
	if err != nil {
		response.Err(c, err)
		return
	}

	response.Success(c, http.StatusCreated, mapper.ToResponse(*app))
}

func (h *Handler) GetMine(c *gin.Context) {
	apps, err := h.service.GetMine(httputil.CallerID(c))
	if err != nil {
		response.Err(c, err)
		return
	}

	response.Success(c, http.StatusOK, mapper.ToResponseList(apps))
}

func (h *Handler) GetByJob(c *gin.Context) {
	jobID, err := httputil.ParseID(c, "id")
	if err != nil {
		return
	}

	apps, err := h.service.GetByJob(httputil.CallerID(c), jobID)
	if err != nil {
		response.Err(c, err)
		return
	}

	response.Success(c, http.StatusOK, mapper.ToResponseList(apps))
}
