package module

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Module interface {
	RegisterRoutes(r *gin.RouterGroup)
	AutoMigrate(db *gorm.DB)
}
