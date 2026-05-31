package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"github.com/mytheresa/go-hiring-challenge/app/config"
	"github.com/mytheresa/go-hiring-challenge/app/database"
	"github.com/mytheresa/go-hiring-challenge/app/server"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %s", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	db, closeDB, err := database.Open(cfg.Postgres)
	if err != nil {
		log.Fatalf("open database: %s", err)
	}

	srv, err := server.New(cfg, db, closeDB)
	if err != nil {
		log.Fatalf("create server: %s", err)
	}

	if err := srv.Run(ctx); err != nil {
		log.Fatalf("run server: %s", err)
	}
}
