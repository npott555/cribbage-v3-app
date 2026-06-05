package main

import (
	"log"
	"net/http"

	"cribbage-v3/backend/api"
	"cribbage-v3/backend/auth"
	"cribbage-v3/backend/db"
)

func main() {
	database, err := db.Open(db.ConfigFromEnv())
	if err != nil {
		log.Fatal(err)
	}
	defer database.Close()

	if err := db.Migrate(database); err != nil {
		log.Fatal(err)
	}

	authStore := auth.NewStore(database)
	mux := http.NewServeMux()
	api.RegisterRoutes(mux, authStore)

	addr := ":8080"
	log.Printf("cribbage API listening on %s", addr)
	if err := http.ListenAndServe(addr, api.WithCORS(mux)); err != nil {
		log.Fatal(err)
	}
}
