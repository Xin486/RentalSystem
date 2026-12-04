package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"rentalsystem/internal/rental"
	"time"
)

func main() {
	src := flag.String("sqlite-backup", "", "Path to consistent SQLite 1.3 backup")
	flag.Parse()
	if *src == "" || os.Getenv("RENTAL_DATABASE_URL") == "" {
		log.Fatal("require --sqlite-backup and RENTAL_DATABASE_URL")
	}
	s, e := rental.Open(os.Getenv("RENTAL_DATABASE_URL"), "")
	if e != nil {
		log.Fatalf("PostgreSQL unavailable (%T)", e)
	}
	defer s.DB.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	if e = s.Init(ctx, "", ""); e != nil {
		log.Fatal(e)
	}
	n, e := rental.MigrateV13(ctx, *src, s)
	if e != nil {
		log.Fatalf("migration rolled back: %v", e)
	}
	b, _ := json.Marshal(n)
	fmt.Println(string(b))
}
