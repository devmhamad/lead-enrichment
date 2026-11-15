package main

import (
	"encoding/json"
	"log"
	"net/http"
	"net/mail"
	"strings"
)

type Lead struct {
	Name   string `json:"name"`
	Email  string `json:"email"`
	Domain string `json:"domain"`
}

func enrichLead(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var lead Lead

	err := json.NewDecoder(r.Body).Decode(&lead)

	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	lead.Name = strings.TrimSpace(lead.Name)
	lead.Email = strings.TrimSpace(lead.Email)

	if lead.Name == "" {
		http.Error(w, "Name is required", http.StatusBadRequest)
		return
	}

	address, err := mail.ParseAddress(lead.Email)
	if err != nil || address.Address != lead.Email {
		http.Error(w, "Invalid email", http.StatusBadRequest)
		return
	}

	parts := strings.Split(lead.Email, "@")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		http.Error(w, "Invalid email", http.StatusBadRequest)
		return
	}

	lead.Domain = strings.ToLower(parts[1])

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(lead)
}

func main() {
	http.HandleFunc("/api/enrich", enrichLead)

	log.Println("Server running at http://127.0.0.1:8080")
	log.Fatal(http.ListenAndServe("127.0.0.1:8080", nil))
}
