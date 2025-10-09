// @title       Nomad Ai-Agent API
// @version     1.0
// @description This is the API documentation for AI-Agent.
// @host        localhost
// @BasePath    /api

package main

import (
	"fmt"
	"github.com/AsanovYusup/ai-agent/internal/storage"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"log"
	"os"
	"strings"

	_ "github.com/AsanovYusup/ai-agent/docs"

	agentmodule "github.com/AsanovYusup/ai-agent/internal/domain/v1/agent/module"
	chatmodule "github.com/AsanovYusup/ai-agent/internal/domain/v1/chat/module"
	messagemodule "github.com/AsanovYusup/ai-agent/internal/domain/v1/message/module"
	organizationmodule "github.com/AsanovYusup/ai-agent/internal/domain/v1/organization/module"
	usermodule "github.com/AsanovYusup/ai-agent/internal/domain/v1/user/module"
	modulecontract "github.com/AsanovYusup/ai-agent/internal/module"
	"github.com/AsanovYusup/ai-agent/internal/route"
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

	r := gin.Default()
	config := cors.DefaultConfig()

	allowedOriginsEnv := os.Getenv("ALLOWED_ORIGINS")
	if allowedOriginsEnv == "*" {
		config.AllowOrigins = []string{"*"}
	} else {
		allowedOrigins := strings.Split(allowedOriginsEnv, ",")
		config.AllowOrigins = allowedOrigins
	}

	r.Use(cors.New(config))

	api := r.Group("/api")
	v1 := api.Group("/v1")

	modules := []modulecontract.Module{
		agentmodule.New(db),
		chatmodule.New(db),
		messagemodule.New(db),
		organizationmodule.New(db),
		usermodule.New(db),
	}

	for _, m := range modules {
		m.AutoMigrate(db)
		m.RegisterRoutes(v1)
		log.Printf("AutoMigrated module: %T", m)
	}

	route.RegisterInternalSwagger(r)

	if err := r.Run(":8080"); err != nil {
		log.Fatal("Failed to run server:", err)
	}
}
