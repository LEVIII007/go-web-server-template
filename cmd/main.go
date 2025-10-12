package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"go.uber.org/zap"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		fmt.Println("Error loading .env file", err)
	}

	cfg, err := config.LoadConfig()
	if err != nil {
		fmt.Println("Error loading config", err)
	}

	utils.InitLogger(cfg)

	db, err := database.NewPostgresClient(cfg.DatabaseURL, cfg.WorkerCount, cfg.BatchSize)
	if err != nil {
		utils.Zlog.Error("Failed to create database client", zap.Error(err))
	}
	defer db.Close()

	ctx, cancel := context.WithCancel(context.Background())

	go processor.Run(ctx)



	shutdownCh := make(chan os.Signal, 1)
	signal.Notify(shutdownCh, os.Interrupt, syscall.SIGTERM)
	<-shutdownCh

	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	done := make(chan struct{})
	go func() {
		processor.Wait()
		close(done)
	}()

	select {
	case <-done:
		utils.Zlog.Info("✅ Graceful shutdown completed")
	case <-shutdownCtx.Done():
		utils.Zlog.Warn("⚠️ Shutdown timeout exceeded - forcing exit")
	}

	utils.Zlog.Info("🎯 Lightning Orders integrated system shutdown complete")
}
