package repository

import (
	"github.com/AsanovYusup/ai-agent/internal/domain/v1"
	"gorm.io/gorm"
)

type CommandRepository struct {
	db *gorm.DB
}

func NewCommandRepository(db *gorm.DB) *CommandRepository {
	return &CommandRepository{db: db}
}

func (r *CommandRepository) Create(organization *v1.Organization) error {
	return r.db.Create(organization).Error
}

func (r *CommandRepository) Update(organization *v1.Organization) error {
	return r.db.Save(organization).Error
}

func (r *CommandRepository) Delete(organization *v1.Organization) error {
	return r.db.Delete(organization).Error
}
