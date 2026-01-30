package main

import (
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

	// 3. Инициализируем auth client
	authClient := middleware.NewAuthClient(cfg.Auth.ServiceURL)

	// 4. Инициализируем хендлеры
	reportHandler := handler.NewReportHandler(chService)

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
	// protected.HandleFunc("/reports/{id}", reportHandler.GetReportByID).Methods("GET")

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
