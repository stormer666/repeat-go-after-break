package main

import (
	"encoding/json"
	"net/http"
)

type Result struct {
	Name    string `json:"name"`
	Gift    string `json:"gift"`
	Message string `json:"message"`
}
type IncomingJSON struct {
	Name      string `json:"name"`
	GoodDeeds int    `json:"good_deeds"`
	BadDeeds  int    `json:"bad_deeds"`
}

func postCheck(res http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(res, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var data IncomingJSON

	if err := json.NewDecoder(req.Body).Decode(&data); err != nil {
		http.Error(res, "bad request", http.StatusBadRequest)
		return
	}

	if data.Name == "" || data.GoodDeeds < 0 || data.BadDeeds < 0 {
		http.Error(res, "we dont know you!", http.StatusBadRequest)
		return
	}

	var result Result
	switch {
	case data.GoodDeeds > data.BadDeeds:
		result = Result{
			Name:    data.Name,
			Gift:    "PS5",
			Message: "Happy New Year, buddy! Keep going :)",
		}
	case data.GoodDeeds == data.BadDeeds:
		result = Result{
			Name:    data.Name,
			Gift:    "Mandarins",
			Message: "I wish you will be better in next year, twin",
		}
	case data.GoodDeeds < data.BadDeeds:
		result = Result{
			Name:    data.Name,
			Gift:    "Coal",
			Message: "You are such a bad ass guy, see ya",
		}
	}
	output, err := json.Marshal(result)
	if err != nil {
		http.Error(res, "Marshaling failed", http.StatusInternalServerError)
		return
	}
	res.Header().Set("Content-type", "application/json")
	res.Write(output)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/check", postCheck)

	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		panic(err)
	}
}
