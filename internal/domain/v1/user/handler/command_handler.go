package handler

import (
	"github.com/AsanovYusup/ai-agent/internal/domain/v1"
	"github.com/AsanovYusup/ai-agent/internal/domain/v1/user/dto"
	"github.com/AsanovYusup/ai-agent/internal/domain/v1/user/repository"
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

// @Summary Create User
// @Tags User
// @Accept json
// @Produce json
// @Param data body dto.CreateUserDTO true "payload"
// @Success 201 {object} v1.User
// @Router /v1/user [post]
func (h *CommandHandler) Create(c *gin.Context) {
	var req dto.CreateUserDTO

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.validate.Struct(req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user := &v1.User{
		Name:  req.Name,
		Email: req.Email,
	}

	if err := h.repo.Create(user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"user": user})
}

// @Summary Update User
// @Tags User
// @Accept json
// @Produce json
// @Param id path int true "ID"
// @Param data body dto.CreateUserDTO true "User payload"
// @Success 200 {object} v1.User
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /v1/user/{id} [put]
func (h *CommandHandler) Update(c *gin.Context) {
	var req dto.CreateUserDTO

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

	user := &v1.User{
		ID:    uint(id),
		Name:  req.Name,
		Email: req.Email,
	}

	if err := h.repo.Update(user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"user": user})
}

// @Summary Delete User
// @Tags User
// @Produce json
// @Param id path int true "ID"
// @Success 204
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /v1/user/{id} [delete]
func (h *CommandHandler) Delete(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	user := &v1.User{ID: uint(id)}
	if err := h.repo.Delete(user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"user": user})
}
