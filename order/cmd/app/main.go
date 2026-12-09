package main

import (
	"fmt"
	"log"
	"net/http"
	"order-5/internal/config"
	"order-5/internal/handler"
	"order-5/internal/repo"
	"order-5/internal/service"
	"os"
	"time"
)

func main() {

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "err loading %v", err)
		os.Exit(1)
	}
	mux := http.NewServeMux()
	//repo

	r := repo.New()
	// _ = r

	//service
	s := service.New(r)
	// _ = s

	//handler
	h := handler.New(s)
	// _ = h

	// регистрация эндпойттов (ручек)

	mux.HandleFunc("GET /health", h.HealthCheck)
	mux.HandleFunc("POST /order", h.OrderCreate)

	server := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       10 * time.Second, //сколько времени нужно чтобы сервер получил запрос от клиента
		WriteTimeout:      10 * time.Second,
	}
	log.Printf("server starting on %s...", cfg.AppPort)
	if err := server.ListenAndServe(); err != nil {
		fmt.Fprintf(os.Stderr, "error starting server on %s..", cfg.AppPort)
		os.Exit(1)
	}

}
