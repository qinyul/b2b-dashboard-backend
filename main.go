package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	handler "github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/api"
	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/api/auth"
	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/pkg/db"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Note: .env file not found, relying on environment variables")
	}

	// 1. Initialize Database Pool
	log.Println("Initializing database connection...")
	pool := db.GetPool()
	defer func() {
		log.Println("Closing database pool...")
		pool.Close()
	}()

	// 2. Setup HTTP Multiplexer (Router)
	mux := http.NewServeMux()

	// Map routes to your Vercel handlers
	mux.HandleFunc("/api/profile", handler.ProfileHandler)
	mux.HandleFunc("/api/transactions", handler.TransactionHandler)
	mux.HandleFunc("/api/categories", handler.CategoryHandler)
	mux.HandleFunc("/api/auth/login", auth.LoginHandler)
	mux.HandleFunc("/api/auth/register", auth.RegisterHandler)

	// 3. Configure the HTTP Server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
		// Good practice: enforce timeouts to prevent resource exhaustion
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// 4. Start Server in a separate goroutine
	go func() {
		log.Printf("Server starting on port %s...\n", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Listen error: %s\n", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	// kill (no param) default sends syscall.SIGTERM
	// kill -2 is syscall.SIGINT (Ctrl+C)
	// kill -9 is syscall.SIGKILL but can't be caught, so we don't need to add it
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// Block main goroutine until a signal is received
	<-quit
	log.Println("Shutdown signal received. Shutting down gracefully...")

	// Create a deadline context for the shutdown process
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Doesn't block if no connections, but will otherwise wait
	// until the timeout deadline to finish active requests
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exiting")
}
