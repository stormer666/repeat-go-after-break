package main

import (
	"io"
	"net/http"
)

func getSamurai(res http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		http.Error(res, "Only GET supported", http.StatusMethodNotAllowed)
		return
	}
	res.Write([]byte("Hello, Samurai!"))
}

func postSamurai(res http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(res, "Only POST supported", http.StatusMethodNotAllowed)
		return
	}
	body, err := io.ReadAll(req.Body)
	if err != nil {
		http.Error(res, "Invalid body", http.StatusBadRequest)
		return
	}
	res.WriteHeader(http.StatusCreated)
	defer req.Body.Close()
	res.Write([]byte(body))
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/hello", getSamurai)
	mux.HandleFunc("/message", postSamurai)
	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		panic(err)
	}
}
