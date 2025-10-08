package main

import (
	"fmt"
	"github.com/AsanovYusup/ai-agent/internal/storage"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"log"
	"os"

	agentmodule "github.com/AsanovYusup/ai-agent/internal/domain/v1/agent/module"
	chatmodule "github.com/AsanovYusup/ai-agent/internal/domain/v1/chat/module"
	messagemodule "github.com/AsanovYusup/ai-agent/internal/domain/v1/message/module"
	organizationmodule "github.com/AsanovYusup/ai-agent/internal/domain/v1/organization/module"
	usermodule "github.com/AsanovYusup/ai-agent/internal/domain/v1/user/module"
	modulecontract "github.com/AsanovYusup/ai-agent/internal/module"
)

func main() {
	if err := godotenv.Load(".env"); err != nil {
		log.Println("No .env file found or failed to load. Using system env vars.")
	}

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASS"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
	)
	db := storage.Connect(dsn)

	modules := []modulecontract.Module{
		&agentmodule.AgentModule{},
		&chatmodule.ChatModule{},
		&messagemodule.MessageModule{},
		&organizationmodule.OrganizationModule{},
		&usermodule.UserModule{},
	}

	for _, m := range modules {
		m.AutoMigrate(db)
		log.Printf("AutoMigrated module: %T", m)
	}

	r := gin.Default()

	if err := r.Run(":87"); err != nil {
		log.Fatal("Failed to run server:", err)
	}
}
