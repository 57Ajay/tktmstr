package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/57ajay/tktmstr/services/auth-service/config"
	"github.com/57ajay/tktmstr/services/auth-service/database"
	"github.com/57ajay/tktmstr/services/auth-service/handler"
	"github.com/57ajay/tktmstr/services/auth-service/service"
	"github.com/go-chi/chi/v5"
)

const (
	AUTH_SERVER_ADDR = 8080
)

func main() {

	cfg, err := config.LoadConfig()
	if err != nil {
		fmt.Println("Failed to load config")
		os.Exit(69)
	}

	psqlDsn := cfg.PSQL.GetDSN()
	db, err := database.NewDatabase(psqlDsn, cfg.REDIS.GetRedisAddr(), cfg.REDIS.Password, int(cfg.REDIS.DB))
	if err != nil {
		fmt.Printf("Failed to init the db: %s", err.Error())
		return
	}
	defer db.Close()
	fmt.Println("Connected to psql and redis: ", *db)

	router := setupRouter(cfg, db)

	server := &http.Server{
		Addr:         ":" + strconv.Itoa(AUTH_SERVER_ADDR),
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

	fmt.Printf("Auth Server is running on port: %d\n", AUTH_SERVER_ADDR)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	fmt.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		_ = fmt.Errorf("Server forced to shutdown: %s", err.Error())
	}

	fmt.Println("Server shutdown complete")

}

func setupRouter(cfg *config.Config, db *database.DB) *chi.Mux {
	router := chi.NewRouter()

	authService := service.NewAuthService(db.PSQL, db.REDIS, cfg)
	authHandler := handler.NewAuthHandler(authService)
	router.Mount("/api/v1/auth", authHandler.Routes())

	return router

}
