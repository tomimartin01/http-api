package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/tomimartin01/lambda-http-api/internal/adapters/mock"
	"github.com/tomimartin01/lambda-http-api/internal/core"
)

type Request struct {
	Prompt string `json:"prompt"`
}

func main() {
	adapter := &mock.MockAdapter{}

	service := &core.CacheService{
		Storage:    adapter,
		Calculator: adapter,
	}

	http.HandleFunc("/ask", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req Request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		answer, err := service.Query(r.Context(), req.Prompt)
		if err != nil {
			http.Error(w, "Internal error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"answer": answer})
	})

	log.Println("Running on :8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
