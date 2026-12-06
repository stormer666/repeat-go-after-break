package main

import (
	"encoding/json"
	"fmt"
)

type Samurai struct {
	ID         int      `json:"id"`
	Name       string   `json:"name"`
	Rank       string   `json:"rank,omitempty"`
	Level      int      `json:"level,omitempty"`
	Alive      bool     `json:"alive"`
	Weapons    []string `json:"weapons,omitempty"`
	Password   string   `json:"-"`
	SecretCode string   `json:"-"`
}

func main() {
	samurai := Samurai{
		ID:         1,
		Name:       "Kenshin",
		Rank:       "Master",
		Level:      99,
		Alive:      true,
		Weapons:    []string{"katana", "tanto"},
		Password:   "samurai123",
		SecretCode: "Himura",
	}
	s1, err := json.Marshal(samurai)
	if err != nil {
		fmt.Printf("JSON serialization failed: %v\n", err)
		return
	}
	s2, err := json.MarshalIndent(samurai, "", "    ")
	if err != nil {
		fmt.Printf("JSON serialization failed: %v\n", err)
		return
	}

	var newSamurai Samurai
	if err := json.Unmarshal(s1, &newSamurai); err != nil {
		fmt.Printf("JSON deserialization failed: %v\n", err)
		return
	}

	fmt.Println(string(s1))
	fmt.Println(string(s2))
	fmt.Println(newSamurai.Name, newSamurai.Level, newSamurai.Password, newSamurai.SecretCode)
}
