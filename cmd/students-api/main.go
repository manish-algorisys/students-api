package main

import (
	"context"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/manish-alorisys/students-api/internal/config"
	"github.com/manish-alorisys/students-api/internal/http/handlers/student"
	"github.com/manish-alorisys/students-api/internal/storage/sqlite"
)

func main() {
	// load config
	cfg := config.MustLoad()

	// database setup
	storage, err := sqlite.New(cfg)
	if err != nil {
		log.Fatal(err)
	}

	slog.Info("Storage initialized", slog.String("env", cfg.Env), slog.String("version", "1.0.0"))

	// setup router
	router := http.NewServeMux()

	router.HandleFunc("POST /api/students", student.New(storage))
	router.HandleFunc("GET /api/students/{id}", student.GetById(storage))
	router.HandleFunc("GET /api/students", student.GetList(storage))
	router.HandleFunc("PATCH /api/students/{id}", student.UpdateStudent(storage))
	router.HandleFunc("DELETE /api/students/{id}", student.DeleteStudent(storage))

	// setup server
	server := http.Server{
		Addr: cfg.Addr,
		Handler: router,
	}

	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)
	
	go func() {
		slog.Info("Server running at", slog.String("url", "http://"+cfg.Addr))
		err := server.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Server error: %s\n", err.Error())
			os.Exit(1)
			
		}
	} ()
	
	<- done
	
	slog.Info("Server is shutting down...");
	
	ctx, cancel := context.WithTimeout(context.Background(), time.Second * 5)

	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		slog.Error("Failed to shutdown server", slog.String("error", err.Error()))
	}

	slog.Info("Server shutdown successfully")
}