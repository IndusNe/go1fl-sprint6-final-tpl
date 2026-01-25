package main

import (
	"log"
	"net/http"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	//Create log file
	logFile, err := os.OpenFile("logger.txt", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatal(err)
	}
	defer logFile.Close()

	logger := log.New(logFile, "server: ", log.LstdFlags|log.Lshortfile)

	s := server.Server(logger)

	err = http.ListenAndServe(s.Serv.Addr, s.Serv.Handler)
	if err != nil {
		logger.Fatal("ошибка создания сервера")
	}
}
