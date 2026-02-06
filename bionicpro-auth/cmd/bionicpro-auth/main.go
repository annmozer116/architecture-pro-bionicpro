package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/annamozer/architecture-bionicpro/bionicpro-auth/internal/auth"
	"github.com/annamozer/architecture-bionicpro/bionicpro-auth/internal/config"
	"github.com/annamozer/architecture-bionicpro/bionicpro-auth/internal/crypto"
	"github.com/annamozer/architecture-bionicpro/bionicpro-auth/internal/keycloak"
	"github.com/annamozer/architecture-bionicpro/bionicpro-auth/internal/profile"
	"github.com/annamozer/architecture-bionicpro/bionicpro-auth/internal/session"
	"github.com/gorilla/mux"
	_ "github.com/lib/pq"
)

func main() {

	// Load configuration (from env / .env)

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// Initialize Keycloak client (shell implementation)
	kcClient := keycloak.NewClient(&cfg.Keycloak)
	enc, err := crypto.NewAESGCMEncryptorFromString("my-secret-key-or-base64")

	var sessionStore session.Store
	sessionMaxTTL := time.Duration(cfg.Session.MaxAge) * time.Second
	sessionStore = session.NewInMemoryStore(enc, sessionMaxTTL, cfg.Session.IdleTimeout)

	var profileStore profile.Store = profile.NoopStore{}
	if dsn := os.Getenv("PROFILE_DSN"); dsn != "" {
		db, err := sql.Open("postgres", dsn)
		if err != nil {
			log.Fatalf("profile DB open: %v", err)
		}
		if err := db.Ping(); err != nil {
			log.Fatalf("profile DB ping: %v", err)
		}
		profileStore = profile.NewPostgresStore(db)
		log.Printf("Profile store: postgres (auth.user_profiles)")
	}

	// Создаем auth сервис (redirectURI = URL браузера для callback, напр. через nginx localhost:3000)
	authService := auth.NewService(
		kcClient,
		sessionStore,
		profileStore,
		cfg.Session.CookieName,
		cfg.Session.CookieDomain,
		cfg.Session.Secure,
		cfg.Session.HTTPOnly,
		cfg.Session.MaxAge,
		cfg.Auth.RedirectURI,
	)

	// Создаем хендлеры
	authHandler := auth.NewHandler(authService)

	// CORS middleware for frontend (session cookie sent cross-origin)
	frontendOrigin := os.Getenv("FRONTEND_ORIGIN")
	if frontendOrigin == "" {
		frontendOrigin = "http://localhost:3000"
	}
	router := mux.NewRouter()
	router.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", frontendOrigin)
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	})
	// Public routes
	router.HandleFunc("/api/login", authHandler.Login).Methods("GET", "POST")
	router.HandleFunc("/api/logout", authHandler.Logout).Methods("POST")
	router.HandleFunc("/api/validate", authHandler.ValidateSession).Methods("GET")
	router.HandleFunc("/api/callback", authHandler.CallbackHandler).Methods("GET")

	router.HandleFunc("/api/me", authHandler.Me).Methods("GET")

	// Health check
	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	srv := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout * time.Second,
		WriteTimeout: cfg.Server.WriteTimeout * time.Second,
	}
	log.Printf("Server starting on port %s", cfg.Server.Port)
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("server forced to shutdown: %v", err)
	}

	log.Println("bionicpro-auth stopped")
}
