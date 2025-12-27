package main

import (
	"log"

	"github.com/kasariks/letter_api/cmd/api"
	"github.com/kasariks/letter_api/db"
)

func main() {
	db, err := db.NewSQLStorage("db.db")
	if err != nil {
		log.Fatal(err)
	}

	server := api.NewServerAPI(":8080", db)

	if err := server.Run(); err != nil {
		log.Fatal(err)
	}
}
