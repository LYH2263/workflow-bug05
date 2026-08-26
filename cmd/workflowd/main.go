package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/LYH2263/go-workflow"
	"github.com/LYH2263/go-workflow/console"
)

func main() {
	addr := ":8233"
	if v := os.Getenv("WORKFLOWD_ADDR"); v != "" {
		addr = v
	}
	eng := workflow.New()
	srv := console.NewServer(eng, addr)
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()
	log.Printf("workflowd listening on %s", addr)
	if err := srv.Start(ctx); err != nil && err != context.Canceled {
		log.Fatalf("server: %v", err)
	}
	_ = eng.Close()
}
