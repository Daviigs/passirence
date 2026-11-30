package main

import (
	"context"

	"api-passirence/internal/config"
	"api-passirence/internal/database"
	"api-passirence/internal/routes"
	"api-passirence/internal/scheduler"
	"log"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Em desenvolvimento lê o .env da pasta da API. Em produção as variáveis
	// vêm do ambiente; a ausência do arquivo não é erro.
	_ = godotenv.Load()

	cfg, err := config.LoadAppConfig()
	if err != nil {
		log.Fatalf("Configuração inválida (veja api-passirence/.env.example):\n%v", err)
	}

	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	database.ConnectDatabase(cfg.DatabaseURL)

	ctx := context.Background()
	scheduler.StartReminderScheduler(ctx)

	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins: cfg.CORSOrigins,
		AllowMethods: []string{
			"GET",
			"POST",
			"PUT",
			"PATCH",
			"DELETE",
			"OPTIONS",
		},
		AllowHeaders: []string{
			"Origin",
			"Content-Type",
			"Authorization",
		},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	routes.SetupRoutes(r)

	if err := r.Run(cfg.Addr()); err != nil {
		log.Fatalf("Erro ao iniciar o servidor: %v", err)
	}
}
