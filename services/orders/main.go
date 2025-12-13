package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"services/orders/internal/handlers"
	"services/orders/internal/service"
	"shared/common"
)

func main() {
	config := common.LoadConfig()
	
	// Initialize store and service (reusing existing code)
	store := service.NewStore()
	svc := service.NewService(store)
	
	// Initialize HTTP handler
	handler := handlers.NewHandler(svc)
	
	server := &http.Server{
		Addr:    ":" + config.Port,
		Handler: handler.SetupRoutes(),
	}

	// Start server in goroutine
	go func() {
		log.Printf("Orders service starting on port %s", config.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}
	log.Println("Server exited")
}
