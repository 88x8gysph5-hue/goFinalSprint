package main

import (
	"log"
	"net/http"
	"os"

	"github.com/88x8gysph5-hue/goFinalSprint/pkg/api"
	"github.com/88x8gysph5-hue/goFinalSprint/pkg/db"
)

var dbFile string

const webDir = "./web"

func main() {
	dbFile = os.Getenv("TODO_DBFILE")
	if len(dbFile) == 0 {
		dbFile = "scheduler.db"
	}
	if err := db.Init(dbFile); err != nil {
		log.Fatal(err)
	}
	mux := http.NewServeMux()
	port := os.Getenv("TODO_PORT")
	if len(port) == 0 {
		port = "7540"
	}
	mux.Handle("/", http.FileServer(http.Dir(webDir)))
	api.Init(mux)
	err := http.ListenAndServe(":"+port, mux)
	if err != nil {
		log.Fatal(err)
	}
}
