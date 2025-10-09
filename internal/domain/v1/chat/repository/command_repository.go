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

func (r *CommandRepository) Create(chat *v1.Chat) error {
	return r.db.Create(chat).Error
}

func (r *CommandRepository) Update(chat *v1.Chat) error {
	return r.db.Save(chat).Error
}

func (r *CommandRepository) Delete(chat *v1.Chat) error {
	return r.db.Delete(chat).Error
}
