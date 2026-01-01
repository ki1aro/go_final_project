package main

import (
	"log"
	"os"

	"github.com/ki1aro/go_final_project/pkg/db"
	"github.com/ki1aro/go_final_project/pkg/server"
)

var dbFileDefault = "scheduler.db"

func main() {
	dbfile := os.Getenv("TODO_DBFILE")

	if dbfile == "" {
		dbfile = dbFileDefault
	}

	database, err := db.Init(dbfile)

	if err != nil {
		log.Fatal(err)
	}
	defer database.Close()

	server.NewServer()
}
