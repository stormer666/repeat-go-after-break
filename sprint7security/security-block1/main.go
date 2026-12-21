package main

import (
	"crypto/rand"
	"fmt"
	"math/big"
)

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func generatePassword(length int) (string, error) {
	if length <= 0 {
		err := fmt.Errorf("длина пароля должна быть больше нуля")
		return "", err
	}
	var password string
	for i := 0; i < length; i++ {
		number, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			return "", err
		}
		index := int(number.Int64())
		symbol := string(charset[index])

		password += symbol
	}
	return password, nil
}

func main() {
	for i := 1; i < 4; i++ {
		output, err := generatePassword(12)
		if err != nil {
			fmt.Println(err)
			continue
		}
		fmt.Printf("Пароль %v: %v\n", i, output)
	}
}
