package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	"cribbage-v3/backend/api"
	"cribbage-v3/backend/auth"
	"cribbage-v3/backend/db"
	"cribbage-v3/backend/engine"
)

func main() {
	config := db.ConfigFromEnv()
	database, err := db.Open(config)
	if err != nil {
		log.Fatal(err)
	}
	defer database.Close()
	if err := db.Migrate(config.DSN); err != nil {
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
