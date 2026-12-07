package main

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

type Samurai struct {
	ID       int      `yaml:"id"`
	Name     string   `yaml:"name"`
	Rank     string   `yaml:"rank"`
	Level    int      `yaml:"level"`
	Alive    bool     `yaml:"alive"`
	Weapons  []string `yaml:"weapons"`
	Password string   `yaml:"-"`
}

func main() {
	samurai := Samurai{
		ID:       1,
		Name:     "Kenshin",
		Rank:     "Master",
		Level:    99,
		Alive:    true,
		Weapons:  []string{"katana", "tanto"},
		Password: "himura123",
	}

	samuraiData, err := yaml.Marshal(&samurai)
	if err != nil {
		fmt.Printf("YAML serialization failed: %v", err)
		return
	}
	fmt.Println(string(samuraiData))
	var newSamurai Samurai

	if err := yaml.Unmarshal(samuraiData, &newSamurai); err != nil {
		fmt.Printf("YAML deserialization failed: %v", err)
		return
	}
	fmt.Printf("Name: %s\nLevel: %v\nWeapons: %s\nPassword: %s", newSamurai.Name, newSamurai.Level, newSamurai.Weapons, newSamurai.Password)
}
