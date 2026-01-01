package server

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/ki1aro/go_final_project/pkg/api"
)

func NewServer() {
	http.Handle("/", http.FileServer(http.Dir("./web")))
	api.Init()

	port := os.Getenv("TODO_PORT")

	if port == "" {
		port = "7540"
	}

	log.Println("Starting server on port " + port)

	err := http.ListenAndServe(fmt.Sprintf(":%s", port), nil)
	if err != nil {
		log.Fatal(err)
	}
}
