package main

import (
	"log"
	"net/http"

	"cribbage-v3/backend/api"
)

func main() {
	mux := http.NewServeMux()
	api.RegisterRoutes(mux)

	addr := ":8080"
	log.Printf("cribbage API listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
