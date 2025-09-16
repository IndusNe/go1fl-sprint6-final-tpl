package main

import (
	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
	"log"
	"os"
)

func main() {
	logger := log.New(os.Stdout, "", log.LstdFlags)
	srv := server.New(logger)
	if err := srv.ListenAndServe(); err != nil {
		logger.Fatal(err)
	}
}
