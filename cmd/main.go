package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	logger := log.New(os.Stdout, "", log.LstdFlags)

	serverInstance := server.CreateServerInstance(logger)

	err := serverInstance.Server.ListenAndServe()
	if err != nil {
		logger.Fatalln("Server error:", err)
	}
}
