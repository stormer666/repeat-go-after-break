package main

import (
	"encoding/json"
	"io"
	"net/http"
)

type Samurai struct {
	Name  string `json:"name"`
	Rank  string `json:"rank"`
	Level int    `json:"level"`
}

func samuraiRegister(res http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(res, "Only POST is supported", http.StatusMethodNotAllowed)
		return
	}
	body, err := io.ReadAll(req.Body)
	if err != nil {
		http.Error(res, "Invalid body", http.StatusBadRequest)
		return
	}
	var samuraiBody Samurai

	if err := json.Unmarshal(body, &samuraiBody); err != nil {
		http.Error(res, "JSON deserialization failed", http.StatusBadRequest)
		return
	}

	if samuraiBody.Name == "" || samuraiBody.Rank == "" || samuraiBody.Level <= 0 {
		http.Error(res, "Invalid data", http.StatusBadRequest)
		return
	}
	output, err := json.Marshal(samuraiBody)
	if err != nil {
		http.Error(res, "JSON serialization failed", http.StatusInternalServerError)
		return
	}
	res.Header().Set("Content-Type", "application/json")
	res.WriteHeader(http.StatusCreated)
	res.Write(output)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/register", samuraiRegister)
	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		panic(err)
	}
}
