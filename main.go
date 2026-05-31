package main

import (
	"embed"
	"log"
	"net/http"
	"os"

	_ "time/tzdata"

	"cosloter/internal/store"
	"cosloter/internal/web"
)

//go:embed templates/*.html
var templatesFS embed.FS

//go:embed static/*
var staticFS embed.FS

func main() {
	dbPath := os.Getenv("COSLOTER_DB")
	if dbPath == "" {
		dbPath = "cosloter.db"
	}
	addr := os.Getenv("COSLOTER_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	st, err := store.Open(dbPath)
	if err != nil {
		log.Fatalf("open store: %v", err)
	}
	defer st.Close()

	srv, err := web.New(st, templatesFS, staticFS)
	if err != nil {
		log.Fatalf("init web: %v", err)
	}

	log.Printf("cosloter listening on %s (db: %s)", addr, dbPath)
	if err := http.ListenAndServe(addr, srv.Handler()); err != nil {
		log.Fatal(err)
	}
}
