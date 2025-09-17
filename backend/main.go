package main

import (
	"encoding/json"
	"math/rand"
	"net/http"
)

type Quote struct {
	Quote string `json:"quote"`
}

var quotes = []string{
	"Stay hungry, stay foolish.",
	"Code is like humor. When you have to explain it, it’s bad.",
	"First, solve the problem. Then, write the code.",
}

func quoteHandler(w http.ResponseWriter, r *http.Request) {
	var q Quote = Quote{Quote: quotes[rand.Intn(len(quotes))]}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(q)
}

func main() {

	http.HandleFunc("/", quoteHandler)
	http.ListenAndServe(":5000", nil)
}
