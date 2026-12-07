package main

import (
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"time"

	"github.com/example/loan-service/internal/bureau"
	"github.com/example/loan-service/internal/clock"
	"github.com/example/loan-service/internal/loan"
)

func main() {
	policyPath := flag.String("policy", "config/policy.yaml", "path to the policy YAML file")
	addr := flag.String("addr", ":8080", "HTTP listen address")
	flag.Parse()

	policy, err := loan.LoadPolicy(*policyPath)
	if err != nil {
		log.Fatalf("load policy: %v", err)
	}

	engine := loan.NewEngine(
		loan.BuildRules(policy),
		clock.RealClock{},
		&bureau.FakeBureau{Score: bureau.Score{Value: 720, AsOf: time.Now()}},
		bureau.NewCache(),
		policy,
	)

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok\n"))
	})
	mux.HandleFunc("/evaluate", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var app loan.Application
		if err := json.NewDecoder(r.Body).Decode(&app); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}
		result, err := engine.Evaluate(r.Context(), app)
		if err != nil {
			http.Error(w, "evaluation failed", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(result)
	})

	log.Printf("loan-service listening on %s", *addr)
	if err := http.ListenAndServe(*addr, mux); err != nil {
		log.Fatalf("server: %v", err)
	}
}
