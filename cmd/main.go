package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	// Создаём логгер, выводящий сообщения в stderr с префиксом и флагами времени
	logger := log.New(os.Stderr, "server: ", log.LstdFlags|log.Lshortfile)

	// Создаём сервер, передавая логгер
	serv := server.NewServer(logger)

	// Запускаем сервер
	if err := serv.HttpServer.ListenAndServe(); err != nil {

		logger.Fatal(err)

	}
}
