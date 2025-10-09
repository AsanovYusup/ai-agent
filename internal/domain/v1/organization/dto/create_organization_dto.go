package dto

type CreateOrganizationDTO struct {
	Name      string `json:"name" binding:"required" validate:"required,max=255"`
	CreatorID uint   `json:"creatorId" binding:"required"`
}
