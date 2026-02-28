package main

import (
	"log"

	"github.com/eThiqa/back/user-service/internal/client"
	"github.com/eThiqa/back/user-service/internal/config"
	"github.com/eThiqa/back/user-service/internal/database"
	"github.com/eThiqa/back/user-service/internal/router"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env (ignore error — env vars may come from Docker/OS)
	_ = godotenv.Load()

	// ── Configuration ────────────────────────────────────────────────
	cfg := config.Load()
	log.Printf("[user-service] environment=%s  port=%s", cfg.Environment, cfg.Port)

	// ── Database ─────────────────────────────────────────────────────
	if err := database.CreateDatabaseIfNotExists(cfg); err != nil {
		log.Printf("[user-service] warning: could not auto-create database: %v", err)
	}

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("[user-service] failed to connect to database: %v", err)
	}
	defer db.Close()
	log.Println("[user-service] connected to PostgreSQL")

	// Run migrations
	if err := database.RunMigrations(db); err != nil {
		log.Fatalf("[user-service] migration failed: %v", err)
	}
	log.Println("[user-service] migrations applied")

	// ── Auth-service client ──────────────────────────────────────────
	authClient := client.NewAuthClient(cfg.AuthSvcURL)

	// ── Router ───────────────────────────────────────────────────────
	engine := router.Setup(db, authClient)

	// ── Start server ─────────────────────────────────────────────────
	log.Printf("[user-service] listening on :%s", cfg.Port)
	if err := engine.Run(":" + cfg.Port); err != nil {
		log.Fatalf("[user-service] server error: %v", err)
	}
}
