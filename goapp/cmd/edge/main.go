package main

import (
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"rentalsystem/internal/rental"
)

func main() {
	dist := rental.Env("RENTAL_DIST", "frontend/dist")
	if _, e := os.Stat(dist + "/index.html"); e != nil {
		log.Fatal("build frontend/dist first")
	}
	dest, e := url.Parse(rental.Env("RENTAL_API_URL", "http://127.0.0.1:8081"))
	if e != nil || dest.Host == "" {
		log.Fatal("invalid core API URL")
	}
	proxy := httputil.NewSingleHostReverseProxy(dest)
	director := proxy.Director
	proxy.Director = func(r *http.Request) {
		director(r)
		r.Header.Del("X-Rental-Client-IP")
		if ip, _, e := net.SplitHostPort(r.RemoteAddr); e == nil {
			r.Header.Set("X-Rental-Client-IP", ip)
		}
	}
	m := http.NewServeMux()
	m.Handle("/api/", proxy)
	m.Handle("/", http.FileServer(http.Dir(dist)))
	addr := rental.Env("RENTAL_WEB_ADDR", "127.0.0.1:8080")
	log.Printf("Frontend listening on %s", addr)
	log.Fatal(rental.Serve(addr, m))
}
