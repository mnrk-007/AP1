package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/mnrk-007/assignment2/internal/server"
	"github.com/mnrk-007/assignment2/internal/store"
	"github.com/mnrk-007/assignment2/internal/worker"
)

func main() {
	st := store.NewStore[string, string]()
	srv := server.New(st)

	w := worker.New(5*time.Second, srv.Stats)
	w.Start()

	httpServer := &http.Server{
		Addr:    ":8080",
		Handler: srv.Handler(),
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		fmt.Println("server listening on :8080")
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()
	fmt.Println("\nshutdown signal received, stopping server...")

	w.Stop()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown error: %v", err)
	}

	fmt.Println("server stopped cleanly")
}
