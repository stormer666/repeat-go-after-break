package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
)

func hashFile(path string) (string, error) {
	file, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	hash := hashString(string(file))

	return hash, nil
}
func checkFile(path, hash string) (bool, error) {
	currentHash, err := hashFile(path)
	if err != nil {
		return false, err
	}

	return currentHash == hash, nil
}
func simpleHash(str string) int {
	strBytes := []byte(str)
	var sum int

	for i := range strBytes {
		sum += int(strBytes[i])
	}
	return sum
}
func checkDocument(document, hash string) bool {
	hashDocument := hashString(document)

	return hashDocument == hash
}
func hashString(str string) string {
	hash := sha256.Sum256([]byte(str))
	encHex := hex.EncodeToString(hash[:])
	return encHex
}

func main() {
	var str []string

	str = append(str, "Kenshin")
	str = append(str, "Kenshin")
	str = append(str, "kenshin")

	for i := 0; i < len(str); i++ {
		output := hashString(str[i])
		fmt.Println(output)
		fmt.Println(len(output))
	}

	originalHash := hashString("Hello Kenshin")

	fmt.Println(checkDocument("Hello Kenshin", originalHash))
	fmt.Println(checkDocument("Hello kenshin", originalHash))
	fmt.Println(checkDocument("Hello Kenshin!", originalHash))
	fmt.Println(checkDocument("", originalHash))

	fmt.Println(simpleHash("abc"))
	fmt.Println(simpleHash("acb"))
	fmt.Println(simpleHash("cab"))
	fmt.Println(simpleHash("abd"))

	if err := os.WriteFile("config.json", []byte("GPT is the best tutor ever!"), 0644); err != nil {
		fmt.Println(err)
		return
	}

	trueHash, err := hashFile("config.json")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(checkFile("config.json", trueHash))

	if err := os.WriteFile("config.json", []byte("Hello world"), 0644); err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(checkFile("config.json", trueHash))

	fmt.Println(checkFile("nonexistent.json", trueHash))
}
