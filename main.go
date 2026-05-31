package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
)

func main() {
	port := flag.Int("port", 2947, "Server port")
	flag.Parse()

	if err := InitDB(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.ServeFile(w, r, "./static/index.html")
		} else {
			http.ServeFile(w, r, "./static/"+r.URL.Path)
		}
	})

	http.HandleFunc("/api/parts", PartsHandler)
	http.HandleFunc("/api/parts/", PartsHandler)
	http.HandleFunc("/api/parts/lowstock", LowStockHandler)
	http.HandleFunc("/api/orders", OrdersHandler)
	http.HandleFunc("/api/orders/status", OrderStatusHandler)
	http.HandleFunc("/api/orders/", OrderPartsHandler)
	http.HandleFunc("/api/stats", StatsHandler)

	addr := fmt.Sprintf(":%d", *port)
	log.Printf("Server starting on http://localhost%s", addr)
	log.Printf("Open http://localhost%s in your browser", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
