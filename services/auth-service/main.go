package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/57ajay/tktmstr/services/auth-service/database"
	"github.com/57ajay/tktmstr/services/auth-service/handlers"
	"github.com/57ajay/tktmstr/services/auth-service/service"
	"github.com/57ajay/tktmstr/services/auth-service/utils"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
)

func main() {
	cfg, err := database.LoadConfig()

	if err != nil {
		fmt.Printf("Failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	db, err := database.NewDatabase(
		cfg.Database.GetDSN(),
		cfg.Redis.GetRedisAddr(),
		cfg.Redis.Password,
		cfg.Redis.DB,
	)
	if err != nil {
		fmt.Printf("Failed to init the db: %s", err.Error())
	}
	defer db.Close()

	router := setupRouter(cfg, db)

	server := &http.Server{
		Addr:         ":" + string(cfg.Database.Port),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Printf("Failed to start server: %s", err.Error())
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	fmt.Println("Shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		_ = fmt.Errorf("Server forced to shutdown: %s", err.Error())
	}

	fmt.Println("Server shutdown complete")

}

func setupRouter(cfg *database.Config, db *database.DB) *chi.Mux {
	router := chi.NewRouter()

	authService := service.NewAuthService(db.PSQL, db.Redis, cfg)

	router.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3000", "http://localhost:8080"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token", "X-Session-ID"},
		ExposedHeaders:   []string{"Link", "X-RateLimit-Limit", "X-RateLimit-Remaining", "X-RateLimit-Reset"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	router.Get("/api/v1", func(w http.ResponseWriter, r *http.Request) {
		utils.RespondJSON(w, http.StatusOK, map[string]string{
			"message": "Fastest way to book ticker",
			"status":  "operational",
			"version": "1.0.0",
		})
	})

	router.Route("/api/v1", func(r chi.Router) {
		authHandler := handlers.NewAuthHandler(authService)

		r.Post("/register", authHandler.Register)
		r.Post("/getByEmail", authHandler.GetByEmail)
	})

	return router

}
