package main

import (
	"context"
	"log"
	"os"
	"rentalsystem/internal/rental"
	"time"
)

func main() {
	s, e := rental.Open(os.Getenv("RENTAL_DATABASE_URL"), os.Getenv("RENTAL_DB_PATH"))
	if e != nil {
		log.Fatalf("database unavailable (%T)", e)
	}
	defer s.DB.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	e = s.Init(ctx, os.Getenv("RENTAL_ADMIN_USERNAME"), os.Getenv("RENTAL_ADMIN_PASSWORD"))
	cancel()
	if e != nil {
		log.Fatalf("database init failed: %v", e)
	}
	addr := rental.Env("RENTAL_API_ADDR", "127.0.0.1:8081")
	reportURL := os.Getenv("RENTAL_REPORT_URL")
	secret := os.Getenv("RENTAL_INTERNAL_TOKEN")
	if reportURL != "" && len(secret) < 24 {
		log.Fatal("RENTAL_INTERNAL_TOKEN requires at least 24 characters")
	}
	log.Printf("RentalSystem %s API listening on %s", rental.Version, addr)
	log.Fatal(rental.Serve(addr, rental.NewAPI(s, reportURL, secret)))
}
