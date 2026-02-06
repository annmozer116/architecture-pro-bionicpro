package main

import (
	"context"
	"log"
	"net/http"

	"github.com/annamozer/report-service/internal/config"
	"github.com/annamozer/report-service/internal/handler"
	"github.com/annamozer/report-service/internal/middleware"
	"github.com/annamozer/report-service/internal/service"
	"github.com/gorilla/mux"
)

func main() {
	// 1. Загружаем конфигурацию
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	// 2. Подключаемся к ClickHouse
	chService, err := service.NewClickHouseService(
		cfg.ClickHouse.DSN,
		cfg.ClickHouse.Database,
		cfg.ClickHouse.Table,
	)
	if err != nil {
		log.Fatal("Failed to connect to ClickHouse:", err)
	}
	defer chService.Close()

	// 3. S3/MinIO client for report files
	s3Svc, err := service.NewS3Service(service.S3Config{
		Endpoint:       cfg.S3.Endpoint,
		Bucket:         cfg.S3.Bucket,
		AccessKey:      cfg.S3.AccessKey,
		SecretKey:      cfg.S3.SecretKey,
		CDNBaseURL:     cfg.S3.CDNBaseURL,
		ReportLinkSalt: cfg.S3.ReportLinkSalt,
	})
	if err != nil {
		log.Fatal("Failed to connect to S3/MinIO:", err)
	}
	if err := s3Svc.EnsureBucket(context.Background()); err != nil {
		log.Printf("Warning: could not ensure S3 bucket %q: %v", cfg.S3.Bucket, err)
	}

	// 4. Инициализируем auth client
	authClient := middleware.NewAuthClient(cfg.Auth.ServiceURL)

	// 5. Инициализируем хендлеры
	reportHandler := handler.NewReportHandler(chService, s3Svc)

	// 5. Настраиваем роутер
	router := mux.NewRouter()

	// Public endpoints
	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// Protected endpoints (требуют аутентификации)
	protected := router.PathPrefix("/api").Subrouter()
	protected.Use(authClient.Middleware)

	protected.HandleFunc("/reports", reportHandler.GetReports).Methods("GET")
	protected.HandleFunc("/reports/file", reportHandler.GetReportFile).Methods("GET")

	// 6. Настраиваем и запускаем сервер
	server := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	log.Printf("Report Service starting on port %s", cfg.Server.Port)
	if err := server.ListenAndServe(); err != nil {
		log.Fatal("Server failed:", err)
	}
}
