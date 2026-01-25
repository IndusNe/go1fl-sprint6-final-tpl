package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

type ServerStruct struct {
	Logger *log.Logger
	Serv   *http.Server
}

func Server(logger *log.Logger) *ServerStruct {
	mux := http.NewServeMux()
	mux.HandleFunc("/upload", handlers.HandlerUpload)
	mux.HandleFunc("/", handlers.HandlerMain)

	httpServer := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ErrorLog:     logger,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	return &ServerStruct{
		Logger: logger,
		Serv:   httpServer,
	}
}
