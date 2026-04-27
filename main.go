package main

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/tauan-lima/go-encurtadorURL/api"
)

func main() {
	if err := run(); err != nil {
		slog.Error("Falha na execução do código", "error", err)
		return
	}
	slog.Info("Todo sistema está offline")
}

func run() error {
	db := make(map[string]string)
	handler := api.NewHandler(db)

	s := http.Server{
		ReadTimeout: 10 * time.Second,
		IdleTimeout: time.Minute,
		WriteTimeout: 10 * time.Second,
		Addr: ":8080",
		Handler: handler,
	}

	if err := s.ListenAndServe(); err != nil {

	}
	return nil
}
