package main

import "fmt"

type Samurai struct {
	ID         int      `json:"id"`
	Name       string   `json:"name"`
	Rank       string   `json:"rank,omitempty"`
	Level      int      `json:"level,omitempty"`
	Alive      bool     `json:"alive"`
	Weapons    []string `json:"weapons,omitempty"`
	Password   string   `json:"-"`
	SecretCode string   `json:"-"`
}
type Location struct {
	City    string `json:"city"`
	Country string `json:"country"`
	Address string `json:"address,omitempty"`
}
type Clan struct {
	ID          int       `json:"id"`
	Name        string    `json:"clan_name"`
	Members     []Samurai `json:"members,omitempty"`
	Location    Location  `json:"location"`
	Active      bool      `json:"active"`
	Description string    `json:"description,omitempty"`
	SecretKey   string    `json:"-"`
}

func main() {
	s1 := Samurai{
		ID:         1,
		Name:       "Kenshin",
		Rank:       "Master",
		Level:      99,
		Alive:      true,
		Weapons:    []string{"katana", "tanto"},
		Password:   "samurai123",
		SecretCode: "HIMURA",
	}
	s2 := Samurai{
		ID:         2,
		Name:       "Atsu",
		Rank:       "",
		Level:      0,
		Alive:      false,
		Weapons:    nil,
		Password:   "warrior456",
		SecretCode: "ATSU",
	}

	clan := Clan{
		ID:          1,
		Name:        "Himura",
		Members:     []Samurai{s1, s2},
		Location:    Location{City: "Kyoto", Country: "Japan", Address: ""},
		Active:      true,
		Description: "",
		SecretKey:   "HIMURA2026",
	}

	fmt.Println(s1, s2, clan)
}

/*
Первый JSON
{
	"id": 1,
	"name": "Kenshin",
	"rank":"Master",
	"level": 99,
	"alive": true,
	"weapons": ["katana", "tanto"]
}
Второй JSON
{
	"id": 2,
	"name": "Atsu",
	"alive": false
}
clan JSON:
{
	"id": 1,
	"clan_name": "Himura",
	"members": [
			{
	"id": 1,
	"name": "Kenshin",
	"rank":"Master",
	"level": 99,
	"alive": true,
	"weapons": ["katana", "tanto"]
		},
	{
	"id": 2,
	"name": "Atsu",
	"alive": false
	}
	],
	"location":{
		"city": "Kyoto",
		"country": "Japan"
	},
	"active": true
}
*/
