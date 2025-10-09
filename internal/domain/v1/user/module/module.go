package module

import (
	"github.com/AsanovYusup/ai-agent/internal/domain/v1"
	"github.com/AsanovYusup/ai-agent/internal/domain/v1/user/handler"
	"github.com/AsanovYusup/ai-agent/internal/domain/v1/user/repository"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type UserModule struct {
	CommandHandler *handler.CommandHandler
	QueryHandler   *handler.QueryHandler
}

func New(db *gorm.DB) *UserModule {
	commandRepo := repository.NewCommandRepository(db)
	queryRepo := repository.NewQueryRepository(db)
	return &UserModule{
		CommandHandler: handler.NewCommandHandler(commandRepo),
		QueryHandler:   handler.NewQueryHandler(queryRepo),
	}
}

func (m *UserModule) RegisterRoutes(r *gin.RouterGroup) {
	route := r.Group("/user")
	route.GET("/", m.QueryHandler.GetAll)
	route.GET("/:id", m.QueryHandler.GetByID)
	route.POST("/", m.CommandHandler.Create)
	route.PUT("/:id", m.CommandHandler.Update)
	route.DELETE("/:id", m.CommandHandler.Delete)
}

func (m *UserModule) AutoMigrate(db *gorm.DB) {
	err := db.AutoMigrate(&v1.User{})
	if err != nil {
		return
	}
}
