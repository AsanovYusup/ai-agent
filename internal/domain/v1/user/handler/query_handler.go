package handler

import (
	"github.com/AsanovYusup/ai-agent/internal/domain/v1/user/repository"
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

// @Summary Get All Users
// @Tags User
// @Produce json
// @Success 200 {array} v1.User
// @Router /v1/user [get]
func (h *QueryHandler) GetAll(c *gin.Context) {
	items, err := h.repo.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, items)
}

// @Summary Get User by ID
// @Tags User
// @Produce json
// @Param id path int true "ID"
// @Success 200 {object} v1.User
// @Router /v1/user/{id} [get]
func (h *QueryHandler) GetByID(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	item, err := h.repo.GetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, item)
}
