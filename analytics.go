package main

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"time"
)

func analytics(w http.ResponseWriter, r *http.Request) {
	url := os.Getenv("ANALYTICS_URL")
	if url == "" {
		url = "http://127.0.0.1:8082/kpi"
	}
	req, err := http.NewRequestWithContext(r.Context(), "GET", url, nil)
	if err != nil {
		send(w, 503, "Analitik tidak tersedia")
		return
	}
	client := http.Client{Timeout: 4 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		send(w, 503, "Analitik tidak tersedia")
		return
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 65537))
	if resp.StatusCode != 200 || err != nil || len(body) > 65536 || !json.Valid(body) {
		send(w, 502, "Analitik gagal")
		return
	}
	send(w, 200, json.RawMessage(body))
}
