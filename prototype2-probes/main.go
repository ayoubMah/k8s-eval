package main

import (
	"fmt"
	"net/http"
)

var db = NewFakeDB()

// Startup probe — is the DB initialized yet?
func startupHandler(w http.ResponseWriter, r *http.Request) {
	if !db.IsReady() {
		http.Error(w, "starting up", http.StatusServiceUnavailable)
		return
	}
	fmt.Fprintln(w, "started")
}

// Readiness probe — ready to serve? fails during slow queries
func readinessHandler(w http.ResponseWriter, r *http.Request) {
	if !db.IsReady() {
		http.Error(w, "not ready", http.StatusServiceUnavailable)
		return
	}
	fmt.Fprintln(w, "ready")
}

// Liveness probe — is app still alive? fails when permanently blocked
func livenessHandler(w http.ResponseWriter, r *http.Request) {
	if !db.IsAlive() {
		http.Error(w, "dead: db blocked", http.StatusServiceUnavailable)
		return
	}
	fmt.Fprintln(w, "alive")
}

// Simulate actual DB usage to trigger slow/blocked states
func queryHandler(w http.ResponseWriter, r *http.Request) {
	if err := db.Query(); err != nil {
		http.Error(w, "query error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	fmt.Fprintln(w, "query ok")
}

func main() {
	http.HandleFunc("/startupz", startupHandler)
	http.HandleFunc("/readyz", readinessHandler)
	http.HandleFunc("/healthz", livenessHandler)
	http.HandleFunc("/query", queryHandler)
	fmt.Println("Server listening on :8080")
	http.ListenAndServe(":8080", nil)
}
