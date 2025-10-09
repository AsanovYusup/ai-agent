package repository

import (
	"github.com/AsanovYusup/ai-agent/internal/domain/v1"
	"gorm.io/gorm"
)

type QueryRepository struct {
	db *gorm.DB
}

func NewQueryRepository(db *gorm.DB) *QueryRepository {
	return &QueryRepository{db: db}
}

func (r *QueryRepository) GetAll() ([]v1.Chat, error) {
	var list []v1.Chat
	err := r.db.Find(&list).Error
	return list, err
}

func (r *QueryRepository) GetByID(id uint) (*v1.Chat, error) {
	var chat v1.Chat
	err := r.db.First(&chat, id).Error
	return &chat, err
}
