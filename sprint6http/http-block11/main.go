package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"
)

func main() {
	path := filepath.Join("archive", "clan", "samurai")

	if err := os.MkdirAll(path, 0755); err != nil {
		log.Fatal(err)
	}

	newPath := filepath.Join(path, "kenshin.txt")

	data := `Name: Kenshin 
Rank: Master 
Level: 99`
	if err := os.WriteFile(newPath, []byte(data), 0644); err != nil {
		log.Fatal(err)
	}
	atsuPath := filepath.Join("archive", "clan", "samurai")
	newAtsuPath := filepath.Join(atsuPath, "atsu.txt")
	dataAtsu := `Name: Atsu 
Rank: Ghost
Level: 85`
	if err := os.WriteFile(newAtsuPath, []byte(dataAtsu), 0644); err != nil {
		log.Fatal(err)
	}
	infoPath := filepath.Join("archive", "clan")
	newInfoPath := filepath.Join(infoPath, "info.txt")
	dataInfo := `Clan: Himura
Location: Kyoto
Members: 2`
	if err := os.WriteFile(newInfoPath, []byte(dataInfo), 0644); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Archive created successfully!")

	file, err := os.ReadFile(newPath)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(file))

	newKenshindata := `Name: Kenshin 
Rank: Master 
Level: 100`
	if err := os.WriteFile(newPath, []byte(newKenshindata), 0644); err != nil {
		log.Fatal(err)
	}
	fileKenshin, err := os.ReadFile(newPath)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(fileKenshin))

	runPath := filepath.Join("archive", "clan", "run.txt")
	runFile, err := os.OpenFile(runPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatal(err)
	}
	defer runFile.Close()
	now := time.Now
	_, err = runFile.WriteString(now().Format("2006-01-02 15:04:05\n"))
	if err != nil {
		log.Fatal(err)
	}

}
