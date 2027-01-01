package main

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"golang.org/x/term"
)

type app struct {
	db       *sql.DB
	code     string
	mu       sync.Mutex
	attempts map[string][]time.Time
}

func main() {
	dir := os.Getenv("ACORNKEEP_DATA")
	if dir == "" {
		dir = "data"
	}
	path, err := filepath.Abs(dir)
	if err != nil {
		log.Fatal(err)
	}
	if err = os.MkdirAll(path, 0700); err != nil {
		log.Fatal(err)
	}
	db, err := openDB(filepath.Join(path, "acornkeep.db"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	a := &app{db: db, attempts: map[string][]time.Time{}}
	if len(os.Args) > 1 {
		if len(os.Args) != 2 || os.Args[1] != "reset-password" {
			log.Fatal("Usage: acornkeep [reset-password]")
		}
		fmt.Print("New password: ")
		p, err := term.ReadPassword(0)
		fmt.Println()
		if err != nil {
			log.Fatal("Use an interactive terminal.")
		}
		fmt.Print("Repeat password: ")
		again, err := term.ReadPassword(0)
		fmt.Println()
		if err != nil || string(p) != string(again) {
			log.Fatal("Passwords differ. Try again.")
		}
		if err = a.password(string(p), false); err != nil {
			log.Fatal(err)
		}
		fmt.Println("Password changed. Sign in again.")
		return
	}
	if _, err = a.hash(); errors.Is(err, sql.ErrNoRows) {
		a.code = random()[:16]
		fmt.Println("One-time setup code:", a.code)
	} else if err != nil {
		log.Fatal(err)
	}
	addr := os.Getenv("ACORNKEEP_LISTEN")
	if addr == "" {
		addr = "127.0.0.1:8787"
	}
	log.Print("Listening on ", addr)
	srv := http.Server{Addr: addr, Handler: http.NewCrossOriginProtection().Handler(a), ReadTimeout: 30 * time.Second, WriteTimeout: 45 * time.Second, IdleTimeout: 90 * time.Second}
	log.Fatal(srv.ListenAndServe())
}
