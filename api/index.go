package handler

import (
	"encoding/json"
	"log"
	"net/http"
)

func Handler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{"error": "method not allowed"})
		return
	}
	log.Printf("request method=%s path=%s version=3", r.Method, r.URL.Path)
	json.NewEncoder(w).Encode(map[string]string{"service": "deploy-lab-go", "status": "ok", "version": "3"})
}
