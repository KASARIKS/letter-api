package api

import (
	"database/sql"
	"log"
	"net/http"

	"github.com/kasariks/letter_api/service/letters"
)

type ServerAPI struct {
	addr string
	db   *sql.DB
}

func NewServerAPI(addr string, db *sql.DB) *ServerAPI {
	return &ServerAPI{
		addr: addr,
		db:   db,
	}
}

func (s *ServerAPI) Run() error {
	router := http.NewServeMux()

	lettersStore := letters.NewStore(s.db)
	lettersHandler := letters.NewHanlder(lettersStore)
	lettersHandler.RegisterRoutes(router)

	log.Println("Listening on", s.addr)

	return http.ListenAndServe(s.addr, router)
}
