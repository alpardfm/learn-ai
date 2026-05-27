package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /analyze", handleAnalyze)
	mux.HandleFunc("GET /health", handleHealth)

	server := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	log.Println("backend starting on :8080")
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

// --- Handlers ---

func handleAnalyze(w http.ResponseWriter, r *http.Request) {
	var req AnalyzeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Input == "" {
		writeError(w, http.StatusUnprocessableEntity, "input is required")
		return
	}

	// Call Python model
	modelResp, err := callModel(req.Input)
	if err != nil {
		log.Printf("model error: %v", err)
		writeError(w, http.StatusBadGateway, "model service unavailable")
		return
	}

	// Validate model response
	if modelResp.Label == "" {
		writeError(w, http.StatusBadGateway, "model returned invalid response")
		return
	}

	// Map to standard response
	writeJSON(w, http.StatusOK, AnalyzeResponse{
		Status: "success",
		Data: AnalyzeData{
			Label: modelResp.Label,
		},
	})
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// --- Model Client ---

var modelClient = &http.Client{Timeout: 5 * time.Second}

func callModel(input string) (*ModelResponse, error) {
	body, err := json.Marshal(map[string]string{"input": input})
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	resp, err := modelClient.Post("http://localhost:5000/predict", "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("call model: %w", err)
	}
	defer resp.Body.Close()
	defer io.Copy(io.Discard, resp.Body)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("model returned status %d", resp.StatusCode)
	}

	var modelResp ModelResponse
	if err := json.NewDecoder(resp.Body).Decode(&modelResp); err != nil {
		return nil, fmt.Errorf("decode model response: %w", err)
	}

	return &modelResp, nil
}

// --- Types ---

type AnalyzeRequest struct {
	Input string `json:"input"`
}

type AnalyzeResponse struct {
	Status string      `json:"status"`
	Data   AnalyzeData `json:"data"`
}

type AnalyzeData struct {
	Label string `json:"label"`
}

type ModelResponse struct {
	Label      string  `json:"label"`
	Confidence float64 `json:"confidence"`
}

// --- Helpers ---

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]any{
		"status":  "error",
		"message": message,
	})
}
