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

func (r *CommandRepository) Create(agent *v1.Agent) error {
	return r.db.Create(agent).Error
}

func (r *CommandRepository) Update(agent *v1.Agent) error {
	return r.db.Save(agent).Error
}

func (r *CommandRepository) Delete(agent *v1.Agent) error {
	return r.db.Delete(agent).Error
}
