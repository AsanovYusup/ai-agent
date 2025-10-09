package module

import (
	"github.com/AsanovYusup/ai-agent/internal/domain/v1"
	"github.com/AsanovYusup/ai-agent/internal/domain/v1/organization/handler"
	"github.com/AsanovYusup/ai-agent/internal/domain/v1/organization/repository"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"log"
)

type OrganizationModule struct {
	CommandHandler *handler.CommandHandler
	QueryHandler   *handler.QueryHandler
}

func New(db *gorm.DB) *OrganizationModule {
	commandRepo := repository.NewCommandRepository(db)
	queryRepo := repository.NewQueryRepository(db)
	return &OrganizationModule{
		CommandHandler: handler.NewCommandHandler(commandRepo),
		QueryHandler:   handler.NewQueryHandler(queryRepo),
	}
}

func (m *OrganizationModule) RegisterRoutes(r *gin.RouterGroup) {
	route := r.Group("/organization")
	route.GET("/", m.QueryHandler.GetAll)
	route.GET("/:id", m.QueryHandler.GetByID)
	route.POST("/", m.CommandHandler.Create)
	route.PUT("/:id", m.CommandHandler.Update)
	route.DELETE("/:id", m.CommandHandler.Delete)
}

func (m *OrganizationModule) AutoMigrate(db *gorm.DB) {
	err := db.AutoMigrate(&v1.Organization{})
	if err != nil {
		log.Fatal("auto migrate err: ", err)
		return
	}
}
