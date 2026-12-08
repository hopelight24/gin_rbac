package main

import (
	"log"
	"os"

	"deshiadvisor_backend/config"
	"deshiadvisor_backend/internal/database"

	// "deshiadvisor_backend/internal/models"
	"deshiadvisor_backend/internal/rbac"
	"deshiadvisor_backend/internal/router"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	cfg := config.Load()

	db, err := database.ConnectPostgres(cfp(cfg.DatabaseURL))
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	if err := database.AutoMigrate(db); err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}

	enforcer, err := rbac.NewEnforcer()
	if err != nil {
		log.Fatalf("failed to init RBAC: %v", err)
	}
	if err := rbac.SyncFromDB(db, enforcer); err != nil {
		log.Printf("rbac initial sync failed: %v", err)
	}

	r := router.New(db, enforcer, cfg)

	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}

// cfp returns first non-empty between env DB_DSN and cfg.DatabaseURL
func cfp(defaultDSN string) string {
	if v := os.Getenv("DB_DSN"); v != "" {
		return v
	}
	return defaultDSN
}
