package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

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

func main() {
	samurai := Samurai{
		ID:       1,
		Name:     "Kenshin",
		Rank:     "Master",
		Level:    99,
		Weapons:  []string{"katana", "tanto"},
		Password: "himura123",
	}

	jsonSamurai, err := json.Marshal(samurai)
	if err != nil {
		fmt.Printf("JSON serialization falied: %v\n", err)
		return
	}
	client := &http.Client{Timeout: 5 * time.Second}
	req, err := http.NewRequest("POST", "http://localhost:8080/archive", bytes.NewReader(jsonSamurai))
	if err != nil {
		fmt.Printf("Request making is bad: %v\n", err)
		return
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := client.Do(req)
	if err != nil {
		fmt.Printf("Request sending is bad: %v\n", err)
		return
	}

	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Printf("Invalid body: %v\n", err)
		return
	}

	fmt.Printf("Status: %d\n", res.StatusCode)
	if res.StatusCode != http.StatusCreated {
		fmt.Println(string(body))
		return
	}
	fmt.Println(string(body))

	var out Samurai

	if err := yaml.Unmarshal(body, &out); err != nil {
		fmt.Printf("YAML deserialization failed: %v", err)
		return
	}

	fmt.Println(out)
}
