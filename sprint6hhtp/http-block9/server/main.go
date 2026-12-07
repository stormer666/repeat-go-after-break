package main

import (
	"encoding/json"
	"io"
	"net/http"

	"gopkg.in/yaml.v3"
)

type Samurai struct {
	ID       int      `json:"id" yaml:"id"`
	Name     string   `json:"name" yaml:"name"`
	Rank     string   `json:"rank" yaml:"rank"`
	Level    int      `json:"level" yaml:"level"`
	Weapons  []string `json:"weapons" yaml:"weapons"`
	Password string   `json:"password" yaml:"-"`
}

func samuraiArchive(res http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(res, "Only POST is supported", http.StatusMethodNotAllowed)
		return
	}
	body, err := io.ReadAll(req.Body)
	if err != nil {
		http.Error(res, "Invalid body", http.StatusBadRequest)
		return
	}
	defer req.Body.Close()

	var newData Samurai
	if err := json.Unmarshal(body, &newData); err != nil {
		http.Error(res, "JSON deserialization failed", http.StatusBadRequest)
		return
	}
	if newData.Name == "" || newData.Rank == "" || newData.ID <= 0 || newData.Level <= 0 {
		http.Error(res, "Invalid input", http.StatusBadRequest)
		return
	}

	yamlData, err := yaml.Marshal(&newData)
	if err != nil {
		http.Error(res, "YAML serialization failed", http.StatusInternalServerError)
		return
	}

	res.Header().Set("Content-Type", "application/yaml")
	res.WriteHeader(http.StatusCreated)
	res.Write(yamlData)

}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/archive", samuraiArchive)
	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		panic(err)
	}
}
