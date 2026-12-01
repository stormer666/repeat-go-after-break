package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

func sendGet() {
	client := &http.Client{Timeout: 5 * time.Second}
	req, err := http.NewRequest(http.MethodGet, "http://localhost:8080/hello", nil)
	if err != nil {
		fmt.Print("\nrequest making is bad")
		return
	}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("\nrequest sending is bad")
		return
	}

	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Print("\ninvalid body")
		return
	}
	fmt.Printf("\nStatus: %d\n", resp.StatusCode)
	fmt.Printf("Body: %s\n", body)
}

func sendPost() {
	client := &http.Client{Timeout: 5 * time.Second}
	data := "\nThe samurai is back!"

	req, err := http.NewRequest(http.MethodPost, "http://localhost:8080/message", strings.NewReader(data))
	if err != nil {
		fmt.Print("\nrequest making is bad")
		return
	}
	req.Header.Set("Content-Type", "text/plain")
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("\nrequest sending is bad")
		return
	}

	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Print("\ninvalid body")
		return
	}
	fmt.Printf("\nStatus: %d\n", resp.StatusCode)
	fmt.Printf("Body: %s\n", body)

}

func sendForm() {
	client := &http.Client{Timeout: 5 * time.Second}
	values := url.Values{}

	values.Set("name", "Kenshin")
	values.Set("clan", "Himura")
	values.Set("weapon", "Katana")
	values.Add("weapon", "Tanto")

	resp, err := client.PostForm("http://localhost:8080/message", values)
	if err != nil {
		fmt.Println("\nrequest sending is bad")
		return
	}

	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Print("\ninvalid body")
		return
	}
	fmt.Printf("\nStatus: %d\n", resp.StatusCode)
	fmt.Printf("Body: %s\n", body)
}

func main() {
	sendGet()
	sendPost()
	sendForm()
}
