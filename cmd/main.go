package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func main() {
	// create logger
	logger := log.New(os.Stdout, "server: ", log.LstdFlags)

	// create dependencies
	s := service.New()
	h := handlers.New(s)
	srv := server.New(logger, h)

	// run server
	if err := srv.Run(); err != nil {
		logger.Fatal(err)
	}
}
