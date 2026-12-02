package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
)

func sendRegistration() {
	client := &http.Client{}
	values := url.Values{}

	values.Set("name", "Kenshin")
	values.Set("clan", "Himura")

	resp, err := client.PostForm("http://localhost:8080/register", values)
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

	clan := resp.Header.Get("X-Clan")

	fmt.Printf("Status: %d\n", resp.StatusCode)
	fmt.Printf("Body: %s", body)
	fmt.Printf("Clan: %s\n", clan)

}

func main() {
	sendRegistration()
}
