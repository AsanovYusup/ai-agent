package module

import (
	"gorm.io/gorm"
)

type Module interface {
	AutoMigrate(db *gorm.DB)
}
