package handlers

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func IndexHandler(res http.ResponseWriter, req *http.Request) {
	http.ServeFile(res, req, "index.html")
}

func UploadHandler(res http.ResponseWriter, req *http.Request) {
	if err := req.ParseMultipartForm(10 << 20); err != nil {
		http.Error(res, "parsing form failed", http.StatusInternalServerError)
		return
	}

	file, header, err := req.FormFile("myFile")
	if err != nil {
		http.Error(res, "invalid data", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	body, err := io.ReadAll(file)
	if err != nil {
		http.Error(res, "invalid body", http.StatusInternalServerError)
		return
	}

	str, err := service.AutoConvert(string(body))
	if err != nil {
		http.Error(res, "conversion failed", http.StatusInternalServerError)
		return
	}

	ext := filepath.Ext(header.Filename)
	name := time.Now().UTC().Format("2006-01-02_15-04-05")
	filename := name + ext
	if err := os.WriteFile(filename, []byte(str), 0644); err != nil {
		http.Error(res, "file making failed", http.StatusInternalServerError)
		return
	}
	res.Header().Set("Content-Type", "text/plain; charset=utf-8")
	res.Write([]byte(str))
}
