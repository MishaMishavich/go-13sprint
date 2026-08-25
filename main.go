package main

import (
	"gp-13sprint/internal/db"
	"gp-13sprint/internal/server"
	"log"
)

const fileName = "scheduler.db"

func main() {
	s, err := db.New(fileName)
	if err != nil {
		log.Printf("Ошибка при инициализации БД: %v", err)
		return
	}
	defer s.DB.Close()

	newServer := server.New(s)

	if err := newServer.Serv.ListenAndServe(); err != nil {
		log.Printf("Ошибка при запуске сервера: %v", err)
		return
	}
}
