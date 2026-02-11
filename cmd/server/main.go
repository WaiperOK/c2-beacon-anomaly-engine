package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/WaiperOK/c2-beacon-anomaly-engine/internal/engine"
)

type request struct {
	Text string `json:"text"`
}

func main() {
	http.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})
	http.HandleFunc("/v1/beacon/analyze", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method_not_allowed", http.StatusMethodNotAllowed)
			return
		}
		var req request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid_json", http.StatusBadRequest)
			return
		}
		out := engine.Analyze(engine.Input{Text: req.Text})
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(out)
	})
	log.Println("c2-beacon-anomaly-engine listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
