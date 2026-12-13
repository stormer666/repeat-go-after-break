package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Name     string `yaml:"name"`
	Clan     string `yaml:"clan"`
	Level    int    `yaml:"level"`
	Location string `yaml:"location"`
	Active   bool   `yaml:"active"`
}

type LogEntry struct {
	Time string `json:"time"`
	IP   string `json:"ip"`
	URL  string `json:"url"`
}

func AnalyzeLogs(path string) map[string]int {
	file, err := os.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	respCount := make(map[string]int)
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		var logEntry LogEntry
		now := scanner.Text()
		if err := json.Unmarshal([]byte(now), &logEntry); err != nil {
			log.Fatal(err)
		}
		respCount[logEntry.IP]++
	}
	if scanner.Err() != nil {
		log.Fatal(scanner.Err())
	}
	return respCount
}
func SaveResults(path string, results map[string]int) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	for ip, count := range results {
		_, err := fmt.Fprintf(file, "%s %d\n", ip, count)
		if err != nil {
			return err
		}
	}
	return nil
}
func ReadLines(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	count := 1
	for scanner.Scan() {
		fmt.Printf("%d: %s\n", count, scanner.Text())
		count++
	}
	return scanner.Err()
}
func SaveConfig(path string, cfg Config) error {
	output, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}
	return os.WriteFile(path, output, 0644)
}

func LoadConfig(path string, cfg *Config) error {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	return yaml.Unmarshal(data, cfg)
}

func main() {
	def := Config{
		Name:     "Kenshin",
		Clan:     "Himura",
		Level:    99,
		Location: "Kyoto",
		Active:   true,
	}
	errLoad := LoadConfig("settings.yaml", &def)
	if errLoad != nil {
		log.Fatal(errLoad)
	}
	fmt.Println(def)
	def.Level++
	errSave := SaveConfig("settings.yaml", def)
	if errSave != nil {
		log.Fatal(errSave)
	}
	errRead := ReadLines("training.log")
	if errRead != nil {
		log.Fatal(errRead)
	}
	result := AnalyzeLogs("access.log")
	errResults := SaveResults("result.txt", result)
	if errResults != nil {
		log.Fatal(errResults)
	}

}
