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

func (r *CommandRepository) Create(message *v1.Message) error {
	return r.db.Create(message).Error
}

func (r *CommandRepository) Update(message *v1.Message) error {
	return r.db.Save(message).Error
}

func (r *CommandRepository) Delete(message *v1.Message) error {
	return r.db.Delete(message).Error
}
