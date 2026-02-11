package main

import (
	"encoding/json"
	"github.com/WaiperOK/c2-beacon-anomaly-engine/internal/engine"
	"log"
	"net/http"
)

type request struct{ Text string }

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
		_ = json.NewEncoder(w).Encode(engine.Analyze(engine.Input{Text: req.Text}))
	})
	log.Println("c2-beacon-anomaly-engine listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
