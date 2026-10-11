package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/KaioBrenner/zagenda/backend/internal/database"
	"github.com/KaioBrenner/zagenda/backend/internal/jobs"
	"github.com/KaioBrenner/zagenda/backend/internal/routes"
	"github.com/KaioBrenner/zagenda/backend/internal/services/whatsapp"
	"github.com/gin-gonic/gin"
)

func main() {
	if mode := os.Getenv("GIN_MODE"); mode != "" {
		gin.SetMode(mode)
	}

	dsn := database.BuildDSN()

	db, err := database.Connect(dsn)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	if err := database.AutoMigrate(db); err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}

	log.Println("database migrated successfully")

	evolutionURL := os.Getenv("EVOLUTION_API_URL")
	if evolutionURL == "" {
		evolutionURL = "http://localhost:8081"
	}
	evolutionKey := os.Getenv("EVOLUTION_API_KEY")
	if evolutionKey == "" {
		log.Fatalf("EVOLUTION_API_KEY is required")
	}

	waClient, err := whatsapp.New(evolutionURL, evolutionKey)
	if err != nil {
		log.Fatalf("failed to create whatsapp client: %v", err)
	}

	cronScheduler := jobs.StartCronScheduler(db, waClient)

	router := gin.Default()
	routes.Register(router, db, waClient)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: router,
	}

	go func() {
		log.Printf("server listening on :%s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("failed to start server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("server forced to shutdown: %v", err)
	}

	cronScheduler.Stop()

	log.Println("server stopped")
}
