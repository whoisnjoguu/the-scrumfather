package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/joho/godotenv/autoload"

	"scrumfather/internal/config"
	"scrumfather/internal/services/queue"
	"scrumfather/internal/server"
)

func gracefulShutdown(apiServer *http.Server, worker *queue.Worker, done chan bool) {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	<-ctx.Done()
	log.Println("shutting down gracefully")
	stop()

	worker.Stop()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := apiServer.Shutdown(shutdownCtx); err != nil {
		log.Printf("server forced to shutdown: %v", err)
	}

	done <- true
}

func main() {
	cfg := config.Load()

	httpServer, srv := server.NewServer(cfg)

	if err := srv.DB().Migrate(); err != nil {
		log.Fatalf("migration failed: %v", err)
	}

	worker := queue.NewWorker(srv.Queue(), srv.DB(), srv.SlackClient(), srv.JiraClient(), cfg)
	go worker.Start(context.Background())

	done := make(chan bool, 1)
	go gracefulShutdown(httpServer, worker, done)

	log.Printf("server starting on port %d", cfg.Port)
	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		panic(fmt.Sprintf("http server error: %s", err))
	}

	<-done
	log.Println("shutdown complete")
}
