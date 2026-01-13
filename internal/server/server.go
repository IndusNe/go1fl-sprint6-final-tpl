package server

import (
	"log"
	"net/http"
	"time"
)

type MyServer struct {
	Logger     *log.Logger
	HTTPServer *http.Server
}

func NewMyServer(logger *log.Logger, indexHandler, uploadHandler http.HandlerFunc) *MyServer {
	mux := http.NewServeMux()

	mux.HandleFunc("/", indexHandler)
	mux.HandleFunc("/upload", uploadHandler)

	svr := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ErrorLog:     logger,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	return &MyServer{
		Logger:     logger,
		HTTPServer: svr,
	}
}
