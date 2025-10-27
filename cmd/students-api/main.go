package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	config "github.com/vxnsh1/students-api/internal"
)

func main() {
	cfg := config.MustLoad()
	

	// Router
	router := http.NewServeMux()

	router.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request){
		w.Write([]byte("welcome to students api"))
	})

	// Server
	server := http.Server{
		Addr: cfg.Addr,
		Handler: router,
	}
	
	slog.Info("Server Started", slog.String("address", cfg.Addr))

	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)
	
	go func(){
		err := server.ListenAndServe()
		if err != nil {
		log.Fatal("Failed to server")
		}
	}()

	<- done

	slog.Info("shutting down the server")
	ctx, cancel := context.WithTimeout(context.Background(), 5 * time.Second)
	defer cancel()

	err := server.Shutdown(ctx)
	if err != nil {
		slog.Error("Failed to shut down server", slog.String("error", err.Error()))
	}

	slog.Info("Server shutdown succesfully")
}