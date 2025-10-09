package handler

import (
	"github.com/AsanovYusup/ai-agent/internal/domain/v1/message/repository"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

type QueryHandler struct {
	repo *repository.QueryRepository
}

func NewQueryHandler(repo *repository.QueryRepository) *QueryHandler {
	return &QueryHandler{repo: repo}
}

// @Summary Get All Messages
// @Tags Message
// @Produce json
// @Success 200 {array} v1.Message
// @Router /v1/message [get]
func (h *QueryHandler) GetAll(c *gin.Context) {
	items, err := h.repo.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, items)
}

// @Summary Get Message by ID
// @Tags Message
// @Produce json
// @Param id path int true "ID"
// @Success 200 {object} v1.Message
// @Router /v1/message/{id} [get]
func (h *QueryHandler) GetByID(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	item, err := h.repo.GetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, item)
}
