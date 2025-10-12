package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

const (
	indexFilePath = "./index.html"
	tmpDirPath    = "./tmp"
)

func HandleGettingRequest(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		http.Error(w, "Invalid request method.", http.StatusBadRequest)
		return
	}

	indexData, err := os.ReadFile(indexFilePath)
	if err != nil {
		http.Error(w, "HTML file can't be read.", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(http.StatusOK)
	w.Write(indexData)
}

func HandleSubmitRequest(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(w, "Invalid request method.", http.StatusBadRequest)
		return
	}

	file, _, err := req.FormFile("myFile")
	if err != nil {
		http.Error(w, "Submitted file can't be opened.", http.StatusBadRequest)
		return
	}

	defer file.Close()

	fileData, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "Submitted file can't be read.", http.StatusInternalServerError)
		return
	}

	convertedText := service.ConvertData(string(fileData))

	err = os.MkdirAll(tmpDirPath, 0755)

	if err == nil {
		convertedFileName := fmt.Sprintf("%s/converted_%s", tmpDirPath, time.Now().Format("2_1_06__15_4_5"))
		convertedFile, err := os.Create(convertedFileName)
		if err == nil {
			convertedFile.WriteString(convertedText)
			defer convertedFile.Close()
		}
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(convertedText))
}
