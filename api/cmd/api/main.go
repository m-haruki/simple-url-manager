package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/m-haruki/simple-url-manager/internal/config"
	"github.com/m-haruki/simple-url-manager/internal/db"
	"github.com/m-haruki/simple-url-manager/internal/server"
)

func main() {
	if err := run(); err != nil {
		log.Println(err)
		os.Exit(1)
	}
}

func run() error {
	// context
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	// config
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	// db
	pool, err := db.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	// server
	server, err := server.CreateServer(cfg, pool)
	if err != nil {
		return err
	}
	// server start
	go server.ListenAndServe()

	// shutdown
	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()
	return server.Shutdown(shutdownCtx)
}
