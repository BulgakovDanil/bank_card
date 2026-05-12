package main

import (
	"log"
	"net/http"

	"github.com/BulgakovDanil/bank_card/internal/api"
	"github.com/BulgakovDanil/bank_card/internal/config"
	"github.com/BulgakovDanil/bank_card/internal/db"
)

func main() {

	db, err := db.Init()
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	api.Init(db)

	addr := config.New().ServerConfig()
	log.Printf("Сервер запущен на %s", addr)

	err = http.ListenAndServe(addr, nil)
	if err != nil {
		log.Fatal(err)
	}
}
