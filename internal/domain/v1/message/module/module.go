package module

import (
	"github.com/AsanovYusup/ai-agent/internal/domain/v1"
	"github.com/AsanovYusup/ai-agent/internal/domain/v1/message/handler"
	"github.com/AsanovYusup/ai-agent/internal/domain/v1/message/repository"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"log"
)

type MessageModule struct {
	CommandHandler *handler.CommandHandler
	QueryHandler   *handler.QueryHandler
}

func New(db *gorm.DB) *MessageModule {
	commandRepo := repository.NewCommandRepository(db)
	queryRepo := repository.NewQueryRepository(db)
	return &MessageModule{
		CommandHandler: handler.NewCommandHandler(commandRepo),
		QueryHandler:   handler.NewQueryHandler(queryRepo),
	}
}

func (m *MessageModule) RegisterRoutes(r *gin.RouterGroup) {
	route := r.Group("/message")
	route.GET("/", m.QueryHandler.GetAll)
	route.GET("/:id", m.QueryHandler.GetByID)
	route.POST("/", m.CommandHandler.Create)
	route.PUT("/:id", m.CommandHandler.Update)
	route.DELETE("/:id", m.CommandHandler.Delete)
}

func (m *MessageModule) AutoMigrate(db *gorm.DB) {
	err := db.AutoMigrate(&v1.Message{})
	if err != nil {
		log.Fatal("auto migrate err: ", err)
		return
	}
}
