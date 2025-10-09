package handler

import (
	"github.com/AsanovYusup/ai-agent/internal/domain/v1"
	"github.com/AsanovYusup/ai-agent/internal/domain/v1/message/dto"
	"github.com/AsanovYusup/ai-agent/internal/domain/v1/message/repository"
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

// @Summary Create Message
// @Tags Message
// @Accept json
// @Produce json
// @Param data body dto.CreateMessageDTO true "payload"
// @Success 201 {object} v1.Message
// @Router /v1/message [post]
func (h *CommandHandler) Create(c *gin.Context) {
	var req dto.CreateMessageDTO

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.validate.Struct(req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	message := &v1.Message{
		ChatID:  req.ChatID,
		Sender:  req.Sender,
		Content: req.Content,
	}

	if err := h.repo.Create(message); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": message})
}

// @Summary Update Message
// @Tags Message
// @Accept json
// @Produce json
// @Param id path int true "ID"
// @Param data body dto.CreateMessageDTO true "Message payload"
// @Success 200 {object} v1.Message
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /v1/message/{id} [put]
func (h *CommandHandler) Update(c *gin.Context) {
	var req dto.CreateMessageDTO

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

	message := &v1.Message{
		ID:      uint(id),
		ChatID:  req.ChatID,
		Sender:  req.Sender,
		Content: req.Content,
	}

	if err := h.repo.Update(message); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": message})
}

// @Summary Delete Message
// @Tags Message
// @Produce json
// @Param id path int true "ID"
// @Success 204
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /v1/message/{id} [delete]
func (h *CommandHandler) Delete(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	message := &v1.Message{ID: uint(id)}
	if err := h.repo.Delete(message); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": message})
}
