package handler

import (
	"github.com/AsanovYusup/ai-agent/internal/domain/v1"
	"github.com/AsanovYusup/ai-agent/internal/domain/v1/chat/dto"
	"github.com/AsanovYusup/ai-agent/internal/domain/v1/chat/repository"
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

// @Summary Create Chat
// @Tags Chat
// @Accept json
// @Produce json
// @Param data body dto.CreateChatDTO true "payload"
// @Success 201 {object} v1.Chat
// @Router /v1/chat [post]
func (h *CommandHandler) Create(c *gin.Context) {
	var req dto.CreateChatDTO

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.validate.Struct(req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	chat := &v1.Chat{
		AgentID: req.AgentID,
	}

	if err := h.repo.Create(chat); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"chat": chat})
}

// @Summary Update Chat
// @Tags Chat
// @Accept json
// @Produce json
// @Param id path int true "ID"
// @Param data body dto.CreateChatDTO true "Chat payload"
// @Success 200 {object} v1.Chat
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /v1/chat/{id} [put]
func (h *CommandHandler) Update(c *gin.Context) {
	var req dto.CreateChatDTO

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

	chat := &v1.Chat{
		ID:      uint(id),
		AgentID: req.AgentID,
	}

	if err := h.repo.Update(chat); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"chat": chat})
}

// @Summary Delete Chat
// @Tags Chat
// @Produce json
// @Param id path int true "ID"
// @Success 204
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /v1/chat/{id} [delete]
func (h *CommandHandler) Delete(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	chat := &v1.Chat{ID: uint(id)}
	if err := h.repo.Delete(chat); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"chat": chat})
}
