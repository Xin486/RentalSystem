package main

import (
	"log"
	"os"
	"rentalsystem/internal/rental"
)

func main() {
	secret := os.Getenv("RENTAL_INTERNAL_TOKEN")
	if len(secret) < 24 {
		log.Fatal("RENTAL_INTERNAL_TOKEN requires at least 24 characters")
	}
	s, e := rental.Open(os.Getenv("RENTAL_REPORT_DATABASE_URL"), os.Getenv("RENTAL_DB_PATH"))
	if e != nil {
		log.Fatalf("reports database unavailable (%T)", e)
	}
	defer s.DB.Close()
	addr := rental.Env("RENTAL_REPORT_ADDR", "127.0.0.1:8082")
	log.Printf("Reports listening on %s", addr)
	log.Fatal(rental.Serve(addr, rental.NewReports(s, secret)))
}
