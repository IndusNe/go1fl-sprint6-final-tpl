package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

type ServerInstance struct {
	ServerLogger *log.Logger
	Server       *http.Server
}

func CreateServerInstance(logger *log.Logger) ServerInstance {
	router := http.NewServeMux()

	router.HandleFunc("/", handlers.HandleGettingRequest)
	router.HandleFunc("/upload", handlers.HandleSubmitRequest)

	server := http.Server{
		Addr:         ":8080",
		Handler:      router,
		ErrorLog:     logger,
		ReadTimeout:  time.Second * 5,
		WriteTimeout: time.Second * 10,
		IdleTimeout:  time.Second * 15,
	}

	return ServerInstance{
		logger,
		&server,
	}
}
