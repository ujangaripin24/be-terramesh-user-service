package main

import (
	"be-terramesh-user-service/internal/config"
	"be-terramesh-user-service/internal/database"
	"be-terramesh-user-service/internal/shared/interceptor"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {

	// database
	cfg, err := config.LoadDatabaseConfig()
	if err != nil {
		log.Fatalf("[SERVICE-USER] Gagal memuat konfigurasi: %v", err)
	}
	db, err := database.ConnectPostgreSQL(cfg.DBDsn)
	if err != nil {
		log.Printf("[SERVICE-USER] Gagal terhubung ke database PostgreSQL: %v", err)
	} else {
		defer db.Close()
	}

	// jwt token config
	tokenCfg, err := config.LoadTokenConfig()
	if err != nil {
		log.Fatalf("[CONFIG] Gagal memuat konfigurasi Token JWT: %v", err)
	}

	userMiddleware := interceptor.VerifyTokenMiddleware(tokenCfg.AccessSecret)

	r := gin.Default()

	fmt.Println("[SERVICE-USER] Server running on port:", cfg.AppPort)
	if err := r.Run(":" + cfg.AppPort); err != nil {
		log.Fatalf("[SERVICE-USER] Gagal menjalankan server: %v", err)
	}
}
