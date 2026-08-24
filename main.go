package main

import (
	"gp-13sprint/internal/db"
	"gp-13sprint/internal/server"
	"log"
)

const fileName = "scheduler.db"

func main() {
	s := db.New(fileName)
	defer s.DB.Close()

	newServer := server.New(s)

	if err := newServer.Serv.ListenAndServe(); err != nil {
		log.Fatalf("Ошибка при запуске сервера: %v", err)
	}
}
