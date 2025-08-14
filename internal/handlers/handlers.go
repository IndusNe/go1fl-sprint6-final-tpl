package handlers

import (
	"fmt"
	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
	"io"
	"net/http"
	"os"
	"time"
)

func HandleIndex(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "index.html")
}

func HandleUpload(w http.ResponseWriter, r *http.Request) {
	file, _, err := r.FormFile("myFile")
	if err != nil {
		message := fmt.Sprintf("Ошибка извлечения файла: %v", err)
		http.Error(w, message, http.StatusInternalServerError)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		message := fmt.Sprintf("Ошибка чтения файла: %v", err)
		http.Error(w, message, http.StatusInternalServerError)
		return
	}

	content := string(data)
	encodedContent := service.ToggleMorse(content)
	name := time.Now().UTC().String()
	err = os.WriteFile(name, []byte(encodedContent), 0644)
	if err != nil {
		message := fmt.Sprintf("Ошибка сохранения файла: %v", err)
		http.Error(w, message, http.StatusInternalServerError)
	}
	r.Header.Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, encodedContent)
}
