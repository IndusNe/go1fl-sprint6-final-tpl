package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func HandlerMain(w http.ResponseWriter, r *http.Request) {
	path := filepath.Join("..", "index.html")
	http.ServeFile(w, r, path)
}

func HandlerUpload(w http.ResponseWriter, r *http.Request) {

	r.ParseMultipartForm(10 << 20)

	file, _, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, "ошибка при получении файла", http.StatusBadRequest)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "ошибка при чтении файла", http.StatusInternalServerError)
		return
	}

	text := string(data)

	result := service.Service(text)

	//Create results folder
	err = os.MkdirAll("../results", 0755)
	if err != nil {
		http.Error(w, "не удалось создать папку результатов", http.StatusInternalServerError)
		return
	}

	//Create file
	name := time.Now().UTC().String() + filepath.Ext("MyFile")
	resFile, err := os.OpenFile(filepath.Join("../results", name), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0755)
	if err != nil {
		http.Error(w, "ошибка при создании файла результата", http.StatusInternalServerError)
		fmt.Println(name)
		return
	}
	defer resFile.Close()

	//Write result
	_, err = resFile.WriteString(result)
	if err != nil {
		http.Error(w, "ошибка записи результата в файл результата", http.StatusInternalServerError)
		return
	}

	w.Write([]byte(result))
}
