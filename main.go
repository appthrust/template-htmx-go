package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

func status(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"service": "htmx-go", "databaseConfigured": os.Getenv("DATABASE_URL") != ""})
}

func home(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, "<!doctype html><html lang=\"en\"><head><meta charset=\"utf-8\"><meta name=\"viewport\" content=\"width=device-width,initial-scale=1\"><script src=\"https://unpkg.com/htmx.org@2.0.4\"></script><title>htmx + Go</title></head><body style=\"font-family:system-ui,sans-serif;padding:2rem\"><h1>htmx + Go</h1><button hx-get=\"/fragment\" hx-target=\"#result\">Load status</button><div id=\"result\"></div></body></html>")
}

func fragment(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, "<p>AppThrust template running.</p>")
}

func main() {
	http.HandleFunc("/", home)
	http.HandleFunc("/fragment", fragment)
	http.HandleFunc("/healthz", status)
	if err := http.ListenAndServe(":8080", nil); err != nil {
		panic(err)
	}
}
