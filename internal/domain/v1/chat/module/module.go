package module

import (
	"github.com/AsanovYusup/ai-agent/internal/domain/v1"
	"github.com/AsanovYusup/ai-agent/internal/domain/v1/chat/handler"
	"github.com/AsanovYusup/ai-agent/internal/domain/v1/chat/repository"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"log"
)

type ChatModule struct {
	CommandHandler *handler.CommandHandler
	QueryHandler   *handler.QueryHandler
}

func New(db *gorm.DB) *ChatModule {
	commandRepo := repository.NewCommandRepository(db)
	queryRepo := repository.NewQueryRepository(db)
	return &ChatModule{
		CommandHandler: handler.NewCommandHandler(commandRepo),
		QueryHandler:   handler.NewQueryHandler(queryRepo),
	}
}

func (m *ChatModule) RegisterRoutes(r *gin.RouterGroup) {
	route := r.Group("/chat")
	route.GET("/", m.QueryHandler.GetAll)
	route.GET("/:id", m.QueryHandler.GetByID)
	route.POST("/", m.CommandHandler.Create)
	route.PUT("/:id", m.CommandHandler.Update)
	route.DELETE("/:id", m.CommandHandler.Delete)
}

func (m *ChatModule) AutoMigrate(db *gorm.DB) {
	err := db.AutoMigrate(&v1.Chat{})
	if err != nil {
		log.Fatal("auto migrate err: ", err)
		return
	}
}
