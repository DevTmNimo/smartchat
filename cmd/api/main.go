package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte("The server is running healthy"))
	})

	srv := http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	go func() {
		fmt.Println("Server has started on port : 8080")
		if err := srv.ListenAndServe(); err != http.ErrServerClosed {
			log.Fatal("Server closed")
		}
	}()

	<-ctx.Done()

	shutdownCtx, cancel() := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()
	srv.Shutdown(shutdownCtx)
}
