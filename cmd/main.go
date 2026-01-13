package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {

	logger := log.New(os.Stdout, "MORSE_SERVER: ", log.LstdFlags)

	srv := server.NewMyServer(
		logger,
		handlers.HandleIndex,
		handlers.HandleUpload,
	)

	logger.Println("Сервер успешно инициализирован и запускается на :8080...")
	err := srv.HTTPServer.ListenAndServe()

	if err != nil {
		logger.Fatal("Критическая ошибка запуска сервера: ", err)
	}
}
