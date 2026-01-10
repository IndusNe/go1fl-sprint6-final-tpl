package handlers

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func IndexHandler(w http.ResponseWriter, r *http.Request) {

	http.ServeFile(w, r, "index.html")
}
func UploadHandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "Ошибка парсинга", http.StatusBadRequest) // Ошибка парсинга — возвращаем 400
		return
	}

	file, handler, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, "Файл не найден в форме. ", http.StatusBadRequest)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "Ошибка при чтении файла", http.StatusBadRequest)
		return
	}
	converted := service.Convert(string(data))
	fileExt := filepath.Ext(handler.Filename)
	fileName := time.Now().UTC().Format("2006-01-02-15-04-05")
	outFile, err := os.Create(fileName + fileExt)
	if err != nil {
		http.Error(w, "Ошибка при создании выходного файла", http.StatusInternalServerError)
		return
	}
	defer outFile.Close()

	if _, err := outFile.WriteString(converted); err != nil {
		http.Error(w, "Ошибка при записи конвертированных данных в файл", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, err = w.Write([]byte(converted))
	if err != nil {
		http.Error(w, "Ошибка при записи ответа", http.StatusInternalServerError)
		return
	}
}
