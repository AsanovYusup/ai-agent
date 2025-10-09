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

func (r *CommandRepository) Create(user *v1.User) error {
	return r.db.Create(user).Error
}

func (r *CommandRepository) Update(user *v1.User) error {
	return r.db.Save(user).Error
}

func (r *CommandRepository) Delete(user *v1.User) error {
	return r.db.Delete(user).Error
}
