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

	"drydock/internal/api"
	"drydock/internal/service"
)

func main() {
	address := env("DRYDOCK_ADDR", "127.0.0.1:21234")
	dataDir := env("DRYDOCK_DATA", "data")
	webRoot := env("DRYDOCK_WEB", "web")
	runtime := service.NewRuntime(dataDir)
	if err := runtime.Restore(context.Background()); err != nil {
		log.Printf("recovery deferred: %v", err)
	}
	server := &http.Server{Addr: address, Handler: api.NewServer(runtime, webRoot).Router(), ReadHeaderTimeout: 5 * time.Second}
	stopped := make(chan os.Signal, 1)
	signal.Notify(stopped, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-stopped
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		server.Shutdown(ctx)
	}()
	log.Printf("DryDock listening on %s", address)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

func env(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
