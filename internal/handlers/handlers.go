package handlers

import (
	"io"
	"net/http"
	"os"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

// HandleRoot ручка для корневого эндпоинта которая возвращает html верстку
func HandleRoot(res http.ResponseWriter, req *http.Request) {
	if req.Method != "GET" {
		res.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	file, err := os.OpenFile("index.html", os.O_RDONLY, 0755)
	if err != nil {
		http.Error(res, err.Error(), http.StatusInternalServerError)
		return
	}
	defer file.Close()

	res.Header().Set("Content-Type", "text/html; charset=utf-8")
	res.WriteHeader(http.StatusOK)
	_, err = io.Copy(res, file)
}

// HandleUpload читает файл из формы, конвертирует в нужный формат, записывает в файл конвертацию и передаёт обратно на сервер
func HandleUpload(res http.ResponseWriter, req *http.Request) {
	if req.Method != "POST" {
		res.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	file, _, err := req.FormFile("myFile")
	if err != nil {
		http.Error(res, err.Error(), http.StatusBadRequest)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(res, err.Error(), http.StatusInternalServerError)
		return
	}

	converted, err := service.IdentifyAndConvertTextFormat(string(data))
	if err != nil {
		http.Error(res, err.Error(), http.StatusInternalServerError)
		return
	}

	newFile, err := os.Create(time.Now().UTC().Format("2006-01-02 15-04-05"))
	if err != nil {
		http.Error(res, err.Error(), http.StatusInternalServerError)
		return
	}
	defer newFile.Close()

	_, err = newFile.Write([]byte(converted))
	if err != nil {
		http.Error(res, err.Error(), http.StatusInternalServerError)
		return
	}
	res.Header().Set("Content-Type", "text/plain; charset=utf-8")
	res.WriteHeader(http.StatusOK)
	res.Write([]byte(converted))

}
