package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	newLogger := log.New(os.Stdout, "[MORSE] ", log.LstdFlags)

	serv := server.NewServer(newLogger)

	err := serv.Server.ListenAndServe()
	if err != nil {
		newLogger.Fatal(err)
	}

}
