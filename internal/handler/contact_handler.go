package handler

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"contacts-api/internal/repository"
	"contacts-api/internal/service"
)

type contactRequest struct {
	Name            string     `json:"name"`
	Phone           string     `json:"phone"`
	Email           string     `json:"email"`
	Company         string     `json:"company"`
	Position        string     `json:"position"`
	Notes           string     `json:"notes"`
	Tags            []string   `json:"tags"`
	LastContactedAt *time.Time `json:"last_contacted_at"`
}

type ContactHandler struct {
	service service.ContactService
}

func NewContactHandler(service service.ContactService) *ContactHandler {
	return &ContactHandler{service: service}
}

// Create handles POST /contacts.
func (h *ContactHandler) Create(c *gin.Context) {
	var req contactRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid request body", err)
		return
	}

	contact, err := h.service.Create(c.Request.Context(), toServiceInput(req))
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": contact})
}

// Get handles GET /contacts/:id.
func (h *ContactHandler) Get(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	contact, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": contact})
}

// Update handles PUT /contacts/:id.
func (h *ContactHandler) Update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var req contactRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid request body", err)
		return
	}

	contact, err := h.service.Update(c.Request.Context(), id, toServiceInput(req))
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": contact})
}

// Delete handles DELETE /contacts/:id.
func (h *ContactHandler) Delete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		writeServiceError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// List handles GET /contacts.
func (h *ContactHandler) List(c *gin.Context) {
	page := parsePositiveInt(c.Query("page"), 1)
	pageSize := parsePositiveInt(c.Query("page_size"), 20)
	if pageSize > 100 {
		pageSize = 100
	}

	filter := repository.ContactFilter{
		Search: c.Query("search"),
		Tag:    c.Query("tag"),
		Sort:   c.Query("sort"),
		Page:   page,
		Size:   pageSize,
	}

	contacts, total, err := h.service.List(c.Request.Context(), filter)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "failed to list contacts", err)
		return
	}

	totalPages := int64(0)
	if total > 0 {
		totalPages = (total + int64(pageSize) - 1) / int64(pageSize)
	}

	c.JSON(http.StatusOK, gin.H{
		"data": contacts,
		"pagination": gin.H{
			"page":        page,
			"page_size":   pageSize,
			"total":       total,
			"total_pages": totalPages,
		},
	})
}

func toServiceInput(req contactRequest) service.ContactInput {
	return service.ContactInput{
		Name:            req.Name,
		Phone:           req.Phone,
		Email:           req.Email,
		Company:         req.Company,
		Position:        req.Position,
		Notes:           req.Notes,
		Tags:            req.Tags,
		LastContactedAt: req.LastContactedAt,
	}
}

func parseID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(c, http.StatusBadRequest, "invalid contact id", err)
		return 0, false
	}
	return id, true
}

func parsePositiveInt(raw string, fallback int) int {
	value, err := strconv.Atoi(raw)
	if err != nil || value < 1 {
		return fallback
	}
	return value
}

func writeServiceError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		writeError(c, http.StatusNotFound, "contact not found", err)
	case errors.Is(err, service.ErrInvalidName),
		errors.Is(err, service.ErrInvalidPhone),
		errors.Is(err, service.ErrInvalidEmail):
		writeError(c, http.StatusBadRequest, service.ErrorMessage(err), err)
	default:
		writeError(c, http.StatusInternalServerError, "internal server error", err)
	}
}

func writeError(c *gin.Context, status int, message string, err error) {
	response := gin.H{"error": gin.H{"code": status, "message": message}}
	if err != nil {
		response["error"].(gin.H)["detail"] = err.Error()
	}
	c.JSON(status, response)
}
