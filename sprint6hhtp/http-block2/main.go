package main

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

func main() {
	sendGet()
	sendPost()
	sendGetV2()
	sendPostV2()
}

func sendPostV2() {
	client := &http.Client{Timeout: 5 * time.Second}
	data := `{"name":"Kenshin","weapon":"katana"}`
	req, err := http.NewRequest(http.MethodPost, "http://localhost:8080/samurai", strings.NewReader(data))
	if err != nil {
		fmt.Print("\nrequest making is bad")
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Add("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		fmt.Print("\ninvalid request")
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Print("\ninvalid body")
		return
	}

	fmt.Printf("\nStatus: %d\n", resp.StatusCode)
	fmt.Printf("Type of request: POST\n")
	fmt.Printf("Body: %s\n", body)

}
func sendGetV2() {
	client := &http.Client{Timeout: 3 * time.Second}
	req, err := http.NewRequest(http.MethodGet, "http://localhost:8080/hello", nil)
	if err != nil {
		fmt.Print("\nrequest making is bad")
		return
	}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Print("\ninvalid request")
		return
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Print("\ninvalid body")
		return
	}
	fmt.Printf("Status: %d\n", resp.StatusCode)
	fmt.Printf("Type of request: GET\n")
	fmt.Printf("Body: %s\n", body)
}
func sendGet() {

	get, err := http.Get("http://localhost:8080/hello")
	if err != nil {
		fmt.Print("\ninvalid request")
		return
	}
	defer get.Body.Close()
	body, err := io.ReadAll(get.Body)
	if err != nil {
		fmt.Print("\ninvalid body")
		return
	}
	fmt.Printf("Status: %d\n", get.StatusCode)
	fmt.Printf("Type of request: GET\n")
	fmt.Printf("Body: %s\n", body)
}

func sendPost() {
	data := `{"name":"Kenshin","weapon":"katana"}`

	post, err := http.Post("http://localhost:8080/samurai", "application/json", strings.NewReader(data))
	if err != nil {
		fmt.Print("\ninvalid request")
		return
	}
	defer post.Body.Close()
	body, err := io.ReadAll(post.Body)
	if err != nil {
		fmt.Print("\ninvalid body")
		return
	}
	fmt.Printf("\nStatus: %d\n", post.StatusCode)
	fmt.Printf("Type of request: POST\n")
	fmt.Printf("Body: %s\n", body)

}
