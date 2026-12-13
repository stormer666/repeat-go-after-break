package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Samurai struct {
	Name  string `json:"name"`
	Rank  string `json:"rank"`
	Level int    `json:"level"`
}

func sendPostJSON() {
	client := &http.Client{Timeout: 5 * time.Second}
	data := Samurai{
		Name:  "Kenshin",
		Rank:  "Master",
		Level: 99,
	}
	send, err := json.Marshal(data)
	if err != nil {
		fmt.Printf("JSON serialization failed: %v", err)
		return
	}
	req, err := http.NewRequest("POST", "http://localhost:8080/register", bytes.NewReader(send))
	if err != nil {
		fmt.Println("request making is bad")
		return
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("request sending is bad")
		return
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("invalid body")
		return
	}
	fmt.Printf("Status: %d\n", resp.StatusCode)
	if resp.StatusCode != http.StatusCreated {
		fmt.Println(body)
		return
	}

	var newData Samurai
	if err := json.Unmarshal(body, &newData); err != nil {
		fmt.Printf("unmarshal failed: %v\n", err)
		return
	}
	fmt.Printf("Body: %+v", newData)
}

func main() {
	sendPostJSON()
}
