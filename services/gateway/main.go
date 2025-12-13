// @title Orders Management System API
// @version 1.0
// @description A microservices-based order management system
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /api
// @schemes http

package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "services/gateway/docs"
	"services/gateway/internal/handlers"
	"shared/common"
)

func main() {
	config := common.LoadConfig()
	
	handler := handlers.NewHandler(config)
	
	server := &http.Server{
		Addr:    ":8080",
		Handler: handler.SetupRoutes(),
	}

	go func() {
		log.Println("Gateway starting on port 8080")
		log.Println("Swagger UI available at: http://localhost:8080/swagger/index.html")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down gateway...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Gateway forced to shutdown: %v", err)
	}
	log.Println("Gateway exited")
}
