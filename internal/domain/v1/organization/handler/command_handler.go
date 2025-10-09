package handler

import (
	"github.com/AsanovYusup/ai-agent/internal/domain/v1"
	"github.com/AsanovYusup/ai-agent/internal/domain/v1/organization/dto"
	"github.com/AsanovYusup/ai-agent/internal/domain/v1/organization/repository"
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

// @Summary Create Organization
// @Tags Organization
// @Accept json
// @Produce json
// @Param data body dto.CreateOrganizationDTO true "payload"
// @Success 201 {object} v1.Organization
// @Router /v1/organization [post]
func (h *CommandHandler) Create(c *gin.Context) {
	var req dto.CreateOrganizationDTO

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.validate.Struct(req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	organization := &v1.Organization{
		CreatorID: req.CreatorID,
		Name:      req.Name,
	}

	if err := h.repo.Create(organization); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"organization": organization})
}

// @Summary Update Organization
// @Tags Organization
// @Accept json
// @Produce json
// @Param id path int true "ID"
// @Param data body dto.CreateOrganizationDTO true "Organization payload"
// @Success 200 {object} v1.Organization
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /v1/organization/{id} [put]
func (h *CommandHandler) Update(c *gin.Context) {
	var req dto.CreateOrganizationDTO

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

	organization := &v1.Organization{
		ID:        uint(id),
		CreatorID: req.CreatorID,
		Name:      req.Name,
	}

	if err := h.repo.Update(organization); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"organization": organization})
}

// @Summary Delete Organization
// @Tags Organization
// @Produce json
// @Param id path int true "ID"
// @Success 204
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /v1/organization/{id} [delete]
func (h *CommandHandler) Delete(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	organization := &v1.Organization{ID: uint(id)}
	if err := h.repo.Delete(organization); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"organization": organization})
}
