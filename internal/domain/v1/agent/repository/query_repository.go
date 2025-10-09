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

func (r *QueryRepository) GetAll() ([]v1.Agent, error) {
	var list []v1.Agent
	err := r.db.Find(&list).Error
	return list, err
}

func (r *QueryRepository) GetByID(id uint) (*v1.Agent, error) {
	var agent v1.Agent
	err := r.db.First(&agent, id).Error
	return &agent, err
}
