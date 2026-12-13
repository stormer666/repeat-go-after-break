package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type Samurai struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Rank  string `json:"rank"`
	Level int    `json:"level"`
}

var samurai = map[int]Samurai{
	1: {ID: 1, Name: "Kenshin", Rank: "Master", Level: 99},
	2: {ID: 2, Name: "Atsu", Rank: "Warrior", Level: 75},
	3: {ID: 3, Name: "Jin", Rank: "Ronin", Level: 85},
}

var nextID = 4

func getSamurai(res http.ResponseWriter, req *http.Request) {
	samuraiJson, err := json.Marshal(samurai)
	if err != nil {
		http.Error(res, "JSON serialization failed", http.StatusInternalServerError)
		return
	}
	res.Header().Set("Content-Type", "application/json")
	res.Write(samuraiJson)
}

func getSamuraiId(res http.ResponseWriter, req *http.Request) {
	reqID := chi.URLParam(req, "id")
	id, err := strconv.Atoi(reqID)
	if err != nil {
		http.Error(res, "Invalid ID", http.StatusBadRequest)
		return
	}

	value, ok := samurai[id]
	if !ok {
		http.Error(res, "Unknown samurai", http.StatusNotFound)
		return
	}
	samuraiJson, err := json.Marshal(value)
	if err != nil {
		http.Error(res, "JSON serialization failed", http.StatusInternalServerError)
		return
	}
	res.Header().Set("Content-Type", "application/json")
	res.Write(samuraiJson)
}
func postSamurai(res http.ResponseWriter, req *http.Request) {
	body, err := io.ReadAll(req.Body)
	if err != nil {
		http.Error(res, "Invalid request", http.StatusBadRequest)
		return
	}
	defer req.Body.Close()
	var data Samurai
	if err := json.Unmarshal(body, &data); err != nil {
		http.Error(res, "JSON deserialization failed", http.StatusBadRequest)
		return
	}
	if data.Name == "" || data.Rank == "" || data.Level <= 0 {
		http.Error(res, "Invalid data", http.StatusBadRequest)
		return
	}
	data.ID = nextID
	samurai[nextID] = data
	nextID++

	samuraiJson, err := json.Marshal(data)
	if err != nil {
		http.Error(res, "JSON serialization failed", http.StatusInternalServerError)
		return
	}
	res.Header().Set("Content-Type", "application/json")
	res.WriteHeader(http.StatusCreated)
	res.Write(samuraiJson)
}
func putSamurai(res http.ResponseWriter, req *http.Request) {
	reqID := chi.URLParam(req, "id")
	id, err := strconv.Atoi(reqID)
	if err != nil {
		http.Error(res, "Invalid ID", http.StatusBadRequest)
		return
	}

	_, ok := samurai[id]
	if !ok {
		http.Error(res, "Unknown samurai", http.StatusNotFound)
		return
	}
	body, err := io.ReadAll(req.Body)
	if err != nil {
		http.Error(res, "Invalid body", http.StatusBadRequest)
		return
	}
	defer req.Body.Close()

	var data Samurai
	if err := json.Unmarshal(body, &data); err != nil {
		http.Error(res, "JSON deserialization failed", http.StatusBadRequest)
		return
	}
	if data.Name == "" || data.Rank == "" || data.Level <= 0 {
		http.Error(res, "Invalid data", http.StatusBadRequest)
		return
	}

	data.ID = id
	samurai[id] = data

	newData, err := json.Marshal(data)
	if err != nil {
		http.Error(res, "JSON serialization failed", http.StatusInternalServerError)
		return
	}

	res.Header().Set("Content-Type", "application/json")
	res.Write(newData)
}
func deleteSamurai(res http.ResponseWriter, req *http.Request) {
	reqID := chi.URLParam(req, "id")
	id, err := strconv.Atoi(reqID)
	if err != nil {
		http.Error(res, "Invalid ID", http.StatusBadRequest)
		return
	}
	_, ok := samurai[id]
	if !ok {
		http.Error(res, "Unknown samurai", http.StatusNotFound)
		return
	}
	delete(samurai, id)
	res.WriteHeader(http.StatusNoContent)
}
func main() {
	r := chi.NewRouter()
	r.Get("/samurai", getSamurai)
	r.Get("/samurai/{id}", getSamuraiId)
	r.Post("/samurai", postSamurai)
	r.Put("/samurai/{id}", putSamurai)
	r.Delete("/samurai/{id}", deleteSamurai)

	err := http.ListenAndServe(":8080", r)
	if err != nil {
		panic(err)
	}
}
