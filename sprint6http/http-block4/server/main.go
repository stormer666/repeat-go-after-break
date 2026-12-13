package main

import (
	"fmt"
	"net/http"
)

func samuraiRegister(res http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(res, "Only POST is supported", http.StatusMethodNotAllowed)
		return
	}

	name := req.PostFormValue("name")
	clan := req.PostFormValue("clan")
	if name == "" || clan == "" {
		http.Error(res, "Invalid request", http.StatusBadRequest)
		return
	}
	res.Header().Set("Content-Type", "text/plain; charset=utf-8")
	res.Header().Set("X-Clan", clan)
	res.WriteHeader(http.StatusCreated)
	join := fmt.Sprintf("Samurai %s joined clan %s!\n", name, clan)
	res.Write([]byte(join))
}

func samuraiHandler(res http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		http.Error(res, "Only GET is supported", http.StatusMethodNotAllowed)
		return
	}
	name := req.FormValue("name")
	if name == "" {
		http.Error(res, "Name is required", http.StatusBadRequest)
		return
	}

	res.Header().Set("Content-Type", "text/plain; charset=utf-8")
	res.WriteHeader(http.StatusOK)

	output := fmt.Sprintf("Welcome, %s!", name)
	res.Write([]byte(output))

}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/samurai", samuraiHandler)
	mux.HandleFunc("/register", samuraiRegister)
	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		panic(err)
	}
}
