package main

import (
	"fmt"
	"net/http"
)

func greeting(res http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		http.Error(res, "Only GET is supported", http.StatusMethodNotAllowed)
		return
	}
	if req.URL.Path != "/" {
		http.Error(res, "Invalid path", http.StatusNotFound)
		return
	}
	res.Header().Set("Content-Type", "text/plain")
	res.Write([]byte("Welcome to the samurai village!"))
}

func headquarter(res http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		http.Error(res, "Only GET is supported", http.StatusMethodNotAllowed)
		return
	}
	res.Header().Set("Content-Type", "text/plain")
	res.Write([]byte("Samurai headquarters"))
}
func territory(res http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		http.Error(res, "Only GET is supported", http.StatusMethodNotAllowed)
		return
	}

	res.Header().Set("Content-Type", "text/plain")
	res.Write([]byte("Samurai territory"))
}

func samuraiName(res http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		http.Error(res, "Only GET is supported", http.StatusMethodNotAllowed)
		return
	}

	res.Header().Set("Content-Type", "text/plain")
	res.Write([]byte("Welcome, Kenshin!"))
}

func clanInfo(res http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		http.Error(res, "Only GET is supported", http.StatusMethodNotAllowed)
		return
	}

	res.Header().Set("Content-Type", "text/plain")
	res.Write([]byte("Himura clan archive"))
}

func clanTerritory(res http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		http.Error(res, "Only GET is supported", http.StatusMethodNotAllowed)
		return
	}

	res.Header().Set("Content-Type", "text/plain")
	res.Write([]byte("Himura clan territory"))
}

func clanSearch(res http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		http.Error(res, "Only GET is supported", http.StatusMethodNotAllowed)
		return
	}
	name := req.FormValue("name")
	if name == "" {
		http.Error(res, "Name is required", http.StatusBadRequest)
		return
	}
	output := fmt.Sprintf("Searching for samurai %s", name)
	res.Header().Set("Content-Type", "text/plain")
	res.Write([]byte(output))

}

func clanRegister(res http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(res, "Only POST is supported", http.StatusMethodNotAllowed)
		return
	}
	name := req.PostFormValue("name")
	if name == "" {
		http.Error(res, "Invalid name", http.StatusBadRequest)
		return
	}
	rank := req.PostFormValue("rank")
	if rank == "" {
		http.Error(res, "Invalid rank", http.StatusBadRequest)
		return
	}
	res.Header().Set("Content-Type", "text/plain")
	res.Header().Set("X-Rank", rank)
	res.WriteHeader(http.StatusCreated)

	output := fmt.Sprintf("Samurai %s registered with rank %s", name, rank)
	res.Write([]byte(output))
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", greeting)
	mux.HandleFunc("/samurai", headquarter)
	mux.HandleFunc("/samurai/", territory)
	mux.HandleFunc("/samurai/kenshin", samuraiName)
	mux.HandleFunc("/clan", clanInfo)
	mux.HandleFunc("/clan/", clanTerritory)
	mux.HandleFunc("/clan/search", clanSearch)
	mux.HandleFunc("/clan/register", clanRegister)

	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		panic(err)
	}

}
