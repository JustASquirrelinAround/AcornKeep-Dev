package main

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"golang.org/x/term"
)

type app struct {
	scans    scanInbox
	db       *sql.DB
	code     string
	mu       sync.Mutex
	attempts map[string][]time.Time
}

func listenAddress() string {
	if addr := os.Getenv("ACORNKEEP_LISTEN"); addr != "" {
		return addr
	}
	return "0.0.0.0:8787"
}

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "scan":
			if err := runScan(os.Args[2:], os.Stdout); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			return
		case "--help", "-h":
			fmt.Println("Usage: acornkeep [reset-password | scan --output scan.json]")
			return
		}
		if len(os.Args) != 2 || os.Args[1] != "reset-password" {
			log.Fatal("Usage: acornkeep [reset-password | scan --output scan.json]")
		}
	}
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
	addr := listenAddress()
	network := "tcp"
	// Go can bind both address families for an IPv4 wildcard on dual-stack hosts.
	if host, _, err := net.SplitHostPort(addr); err == nil && host == "0.0.0.0" {
		network = "tcp4"
	}
	listener, err := net.Listen(network, addr)
	if err != nil {
		log.Fatal(err)
	}
	log.Print("Listening on ", listener.Addr())
	srv := http.Server{Addr: addr, Handler: http.NewCrossOriginProtection().Handler(a), ReadTimeout: 30 * time.Second, WriteTimeout: 45 * time.Second, IdleTimeout: 90 * time.Second}
	log.Fatal(srv.Serve(listener))
}
