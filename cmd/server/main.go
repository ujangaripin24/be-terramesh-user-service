package main

import (
	"be-terramesh-user-service/internal/config"
	"be-terramesh-user-service/internal/database"
	"be-terramesh-user-service/internal/domain/delivery"
	"be-terramesh-user-service/internal/domain/repository"
	"be-terramesh-user-service/internal/domain/usecase"
	"be-terramesh-user-service/internal/shared/interceptor"
	messagebroker "be-terramesh-user-service/internal/shared/message-broker"
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os/signal"
	"sync"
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

	// redis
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

	broker := messagebroker.NewBroker(db, kafkaClient, kafkaCfg.ClientID)

	// dependency injection (clean architecture)
	userRepo := repository.NewPostgresUserRepository(db)
	userUsecase := usecase.NewUserUsecase(userRepo, broker, kafkaCfg)

	companyRepo := repository.NewPostgresCompanyRepository(db)
	companyUsecase := usecase.NewCompanyUsecase(companyRepo)

	// jalankan worker outbox & consumer secara asynchronous di background
	var workerWG sync.WaitGroup
	workerWG.Add(1)
	go func() {
		defer workerWG.Done()
		broker.StartOutboxWorker(appCtx)
	}()

	authEventsConsumer := broker.NewConsumer(kafkaCfg.AuthEventsTopic, kafkaCfg.ConsumerGroup)
	userUsecase.RegisterEventHandlers(authEventsConsumer)
	workerWG.Add(1)
	go func() {
		defer workerWG.Done()
		authEventsConsumer.Start(appCtx)
	}()

	// interceptor / guard middleware
	blacklistChecker := interceptor.NewRedisBlacklistChecker(rdb)
	userMiddleware := interceptor.VerifyTokenMiddleware(tokenCfg.AccessSecret, blacklistChecker)
	userHandler := delivery.NewUserHandler(userUsecase, userMiddleware)
	companyHandler := delivery.NewCompanyHandler(companyUsecase, userMiddleware)

	r := gin.Default()

	r.GET("/user/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  http.StatusOK,
			"message": "[SERVICE-USER] Server Berhasil Berjalan",
			"date":    time.Now().Format("2006-01-02 15:04:05"),
		})
	})

	userHandler.RegisterRoutes(r)
	companyHandler.RegisterRoutes(r)

	srv := &http.Server{
		Addr:    ":" + cfg.AppPort,
		Handler: r,
	}

	serverErr := make(chan error, 1)
	go func() {
		fmt.Println("[SERVICE-USER] Server running on port:", cfg.AppPort)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	select {
	case err := <-serverErr:
		log.Fatalf("[SERVICE-USER] Gagal menjalankan server: %v", err)
	case <-appCtx.Done():
		stop()
		log.Println("[SERVICE-USER] Menerima sinyal berhenti, mematikan server dengan bersih...")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Printf("[SERVICE-USER] Paksa menutup server HTTP: %v", err)
		}

		workerDone := make(chan struct{})
		go func() {
			workerWG.Wait()
			close(workerDone)
		}()

		select {
		case <-workerDone:
		case <-shutdownCtx.Done():
		}

		log.Println("[SERVICE-USER] Server berhasil dimatikan")
	}
}
