package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
)

func Walkdirectory(path string) {
	files, err := os.ReadDir(path)
	if err != nil {
		log.Fatal(err)
	}
	for _, file := range files {
		newPath := filepath.Join(path, file.Name())
		if file.IsDir() {
			fmt.Printf("[DIR] %s\n", newPath)
			Walkdirectory(newPath)
		} else {
			fmt.Printf("[FILE] %s\n", newPath)
		}
	}
}

func FileInfo(path string) {
	fileInfo, err := os.Stat(path)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("File name: %s\n", fileInfo.Name())
	fmt.Printf("File size: %d bytes\n", fileInfo.Size())

	mTime := fileInfo.ModTime()
	fmt.Printf("Last modified: %s\n", mTime.Format("2006-01-02 15:04:05"))
}

func ReadDirectory(path string) {
	files, err := os.ReadDir(path)
	if err != nil {
		log.Fatal(err)
	}

	for _, file := range files {
		if file.IsDir() {
			fmt.Printf("[DIR] %s\n", file.Name())
		} else {
			fmt.Printf("[FILE] %s\n", file.Name())
		}
	}
}
func main() {
	curDir, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Current directory: %s\n", curDir)

	path := filepath.Join("configs", "samurai.json")

	fmt.Printf("File name: %s\n", filepath.Base(path))
	fmt.Printf("Extension: %s\n", filepath.Ext(path))
	fmt.Printf("Parent directory: %s\n", filepath.Dir(path))

	pathWay, err := filepath.Abs(path)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Full path: %s\n", pathWay)

	FileInfo("main.go")
	ReadDirectory("archive")
	Walkdirectory("archive")
}
