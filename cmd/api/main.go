package main

import (
	"log"
	"net/http"

	"github.com/snjessie/biteflow/internal/router"
)

func main() {
	r := router.NewRouter()

	log.Println("BiteFlow server starting on :8080")

	err := http.ListenAndServe(":8080", r)

	if err != nil {
		log.Fatal("BiteFlow server failed", err)
	}
}
