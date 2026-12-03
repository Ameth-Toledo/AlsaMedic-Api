package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"AlsaMedic-Api/src/core/config"
	"AlsaMedic-Api/src/core/database"
	"AlsaMedic-Api/src/core/middleware"
	"AlsaMedic-Api/src/core/security"
	authinfrastructure "AlsaMedic-Api/src/features/auth/infrastructure"
	peopleinfrastructure "AlsaMedic-Api/src/features/peoples/infrastructure"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	ctx := context.Background()
	pool, err := database.NewPostgres(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer pool.Close()

	router := gin.Default()
	router.Use(middleware.CORS(cfg.CORSAllowedOrigins))
	api := router.Group("/api/v1")
	jwtManager := security.NewJWTManager(cfg.JWTSecret, cfg.JWTExpiration)
	authinfrastructure.RegisterAuthDependencies(api, pool, jwtManager)
	peopleinfrastructure.RegisterPeopleDependencies(api, pool)

	server := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: router,
	}

	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}
