package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"
	"time"
)

//go:embed web/templates/*.html
var webFS embed.FS

//go:embed web/static/*
var rawStaticFS embed.FS

var staticFS fs.FS

func init() {
	var err error
	staticFS, err = fs.Sub(rawStaticFS, "web")
	if err != nil {
		log.Fatalf("init static fs: %v", err)
	}
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8090"
	}
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		if _, err := os.Stat("/app/data"); err == nil {
			dbPath = "/app/data/jiddatdex.db"
		} else {
			dbPath = "data/jiddatdex.db"
		}
	}
	adminToken := os.Getenv("ADMIN_TOKEN")
	baseURL := os.Getenv("BASE_URL")

	store, err := OpenStore(dbPath)
	if err != nil {
		log.Fatalf("open sqlite store (%s): %v", dbPath, err)
	}
	defer store.Close()

	srv, err := NewServer(store, adminToken, baseURL)
	if err != nil {
		log.Fatalf("init server: %v", err)
	}

	httpServer := &http.Server{
		Addr:              ":" + port,
		Handler:           srv.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	partsN, vendorsN, physN := store.Stats()
	log.Printf("JiddatDex listening on :%s (db=%s, %d parts, %d vendors, %d physical Karachi)", port, dbPath, partsN, vendorsN, physN)
	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}
