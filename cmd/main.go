package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	newLogger := log.New(os.Stdout, "", log.LstdFlags)
	newServer := server.NewServer(newLogger)
	if err := newServer.ListenAndServe(); err != nil {
		newServer.Fatal(err)
	}
}
