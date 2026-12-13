package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
)

func main() {
	sendPost()
}

func sendPost() {
	client := &http.Client{}
	values := url.Values{}

	values.Set("name", "Kenshin")
	values.Set("rank", "Master")

	resp, err := client.PostForm("http://localhost:8080/clan/register", values)
	if err != nil {
		fmt.Println("\nrequest sending is bad")
		return
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("\ninvalid body")
		return
	}
	rank := resp.Header.Get("X-Rank")

	fmt.Printf("Status: %d\n", resp.StatusCode)
	fmt.Printf("Body: %s\n", body)
	fmt.Printf("Rank: %s\n", rank)
}
