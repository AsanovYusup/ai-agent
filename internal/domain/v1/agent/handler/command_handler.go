package handler

import (
	"github.com/AsanovYusup/ai-agent/internal/domain/v1"
	"github.com/AsanovYusup/ai-agent/internal/domain/v1/agent/dto"
	"github.com/AsanovYusup/ai-agent/internal/domain/v1/agent/repository"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"net/http"
	"strconv"
)

type CommandHandler struct {
	repo     *repository.CommandRepository
	validate *validator.Validate
}

func NewCommandHandler(repo *repository.CommandRepository) *CommandHandler {
	return &CommandHandler{
		repo:     repo,
		validate: validator.New(),
	}
}

// @Summary Create Agent
// @Tags Agent
// @Accept json
// @Produce json
// @Param data body dto.CreateAgentDTO true "payload"
// @Success 201 {object} v1.Agent
// @Router /v1/agent [post]
func (h *CommandHandler) Create(c *gin.Context) {
	var req dto.CreateAgentDTO

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.validate.Struct(req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	agent := &v1.Agent{
		Name:         req.Name,
		Model:        req.Model,
		Provider:     req.Provider,
		SystemPrompt: req.SystemPrompt,
		UserID:       req.UserID,
	}

	if err := h.repo.Create(agent); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"agent": agent})
}

// @Summary Update Agent
// @Tags Agent
// @Accept json
// @Produce json
// @Param id path int true "ID"
// @Param data body dto.CreateAgentDTO true "Agent payload"
// @Success 200 {object} v1.Agent
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /v1/agent/{id} [put]
func (h *CommandHandler) Update(c *gin.Context) {
	var req dto.CreateAgentDTO

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.validate.Struct(req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	agent := &v1.Agent{
		ID:           uint(id),
		Name:         req.Name,
		Model:        req.Model,
		Provider:     req.Provider,
		SystemPrompt: req.SystemPrompt,
		UserID:       req.UserID,
	}

	if err := h.repo.Update(agent); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"agent": agent})
}

// @Summary Delete Agent
// @Tags Agent
// @Produce json
// @Param id path int true "ID"
// @Success 204
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /v1/agent/{id} [delete]
func (h *CommandHandler) Delete(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	agent := &v1.Agent{ID: uint(id)}
	if err := h.repo.Delete(agent); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"agent": agent})
}
