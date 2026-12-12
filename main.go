// Infinitutor is an adaptive web app for learning math and preparing
// for university math placement assessments.
//
// main reads the flags, opens the data file, and starts the HTTP server; the
// app itself lives in the internal packages.
package main

import (
	"flag"
	"log"
	"net/http"

	"github.com/BosBJJ/infinitutor/internal/server"
	"github.com/BosBJJ/infinitutor/internal/store"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "address to listen on (keep on loopback)")
	dataPath := flag.String("data", "data/store.json", "path of the JSON data file")
	flag.Parse()

	st, err := store.Open(*dataPath)
	if err != nil {
		log.Fatalf("open store: %v", err)
	}
	srv := server.New(st)
	log.Printf("Math placement trainer listening on http://%s (data: %s)", *addr, *dataPath)
	log.Fatal(http.ListenAndServe(*addr, srv.Routes()))
}
