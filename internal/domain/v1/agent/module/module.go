package module

import (
	"github.com/AsanovYusup/ai-agent/internal/domain/v1"
	"github.com/AsanovYusup/ai-agent/internal/domain/v1/agent/handler"
	"github.com/AsanovYusup/ai-agent/internal/domain/v1/agent/repository"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AgentModule struct {
	CommandHandler *handler.CommandHandler
	QueryHandler   *handler.QueryHandler
}

func New(db *gorm.DB) *AgentModule {
	commandRepo := repository.NewCommandRepository(db)
	queryRepo := repository.NewQueryRepository(db)
	return &AgentModule{
		CommandHandler: handler.NewCommandHandler(commandRepo),
		QueryHandler:   handler.NewQueryHandler(queryRepo),
	}
}

func (m *AgentModule) RegisterRoutes(r *gin.RouterGroup) {
	route := r.Group("/agent")
	route.GET("/", m.QueryHandler.GetAll)
	route.GET("/:id", m.QueryHandler.GetByID)
	route.POST("/", m.CommandHandler.Create)
	route.PUT("/:id", m.CommandHandler.Update)
	route.DELETE("/:id", m.CommandHandler.Delete)
}

func (m *AgentModule) AutoMigrate(db *gorm.DB) {
	db.AutoMigrate(&v1.Agent{})
}
