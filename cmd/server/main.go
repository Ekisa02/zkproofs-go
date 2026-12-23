package main

import (
	"log"
	"os"

	"github.com/example/zkproofs-go/internal/api"
	"github.com/example/zkproofs-go/internal/store"
)

func main() {
	dbPath := "zkproofs.sqlite3"
	if p := os.Getenv("DB_PATH"); p != "" {
		dbPath = p
	}

db, err := store.NewSQLite(dbPath)
if err != nil {
	log.Fatalf("failed to open db: %v", err)
}

srv := api.NewServer(db)
log.Println("starting server on :8080")
if err := srv.Run(":8080"); err != nil {
	log.Fatalf("server exited: %v", err)
}
