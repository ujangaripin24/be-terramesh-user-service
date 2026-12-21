package main

import (
	"be-terramesh-user-service/internal/config"
	"be-terramesh-user-service/internal/database"
	"be-terramesh-user-service/internal/domain/delivery"
	"be-terramesh-user-service/internal/domain/repository"
	"be-terramesh-user-service/internal/domain/usecase"
	"be-terramesh-user-service/internal/shared/interceptor"
	"context"
	"fmt"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	appCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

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

	// redis (untuk cek blacklist token logout)
	redisCfg, err := config.LoadRedisConfig()
	if err != nil {
		log.Fatalf("[CONFIG] Gagal memuat konfigurasi Redis: %v", err)
	}
	rdb, err := database.ConnectRedis(redisCfg)
	if err != nil {
		log.Fatalf("[REDIS] Status: GAGAL -> %v", err)
	} else {
		defer rdb.Close()
	}

	// jwt token config
	tokenCfg, err := config.LoadTokenConfig()
	if err != nil {
		log.Fatalf("[CONFIG] Gagal memuat konfigurasi Token JWT: %v", err)
	}

	// kafka message broker
	kafkaCfg, err := config.LoadKafkaConfig()
	if err != nil {
		log.Fatalf("[CONFIG] Gagal memuat konfigurasi Kafka: %v", err)
	}

	kafkaClient, err := database.ConnectKafka(kafkaCfg)
	if err != nil {
		log.Printf("[SERVICE-USER] Gagal terhubung ke Kafka: %v", err)
	} else {
		defer kafkaClient.Close()
	}

	// dependency injection (clean architecture)
	userRepo := repository.NewPostgresUserRepository(db)
	userUsecase := usecase.NewUserUsecase(userRepo)

	userConsumer := usecase.NewUserEventConsumer(kafkaClient, userUsecase, kafkaCfg)
	go userConsumer.Start(appCtx)

	// interceptor / guard middleware
	blacklistChecker := interceptor.NewRedisBlacklistChecker(rdb)
	userMiddleware := interceptor.VerifyTokenMiddleware(tokenCfg.AccessSecret, blacklistChecker)
	userHandler := delivery.NewUserHandler(userUsecase, userMiddleware)

	r := gin.Default()

	r.GET("/user/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  http.StatusOK,
			"message": "[SERVICE-USER] Server Berhasil Berjalan",
			"date":    time.Now().Format("2006-01-02 15:04:05"),
		})
	})

	userHandler.RegisterRoutes(r)

	fmt.Println("[SERVICE-USER] Server running on port:", cfg.AppPort)
	if err := r.Run(":" + cfg.AppPort); err != nil {
		log.Fatalf("[SERVICE-USER] Gagal menjalankan server: %v", err)
	}
}
