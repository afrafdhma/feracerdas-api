package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"time"
)

func optimizeRoute(w http.ResponseWriter, r *http.Request) {
	var body json.RawMessage
	if !decode(w, r, &body) {
		return
	}
	url := os.Getenv("OPTIMIZER_URL")
	if url == "" {
		url = "http://127.0.0.1:8081/optimize"
	}
	req, err := http.NewRequestWithContext(r.Context(), "POST", url, bytes.NewReader(body))
	if err != nil {
		send(w, 503, "Optimizer tidak tersedia")
		return
	}
	req.Header.Set("Content-Type", "application/json")
	client := http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		send(w, 503, "Optimizer tidak tersedia")
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode == 422 {
		send(w, 422, "Data rute tidak valid")
		return
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 65537))
	if err != nil || resp.StatusCode != 200 || len(data) > 65536 || !json.Valid(data) {
		send(w, 502, "Balasan optimizer tidak valid")
		return
	}
	send(w, 200, json.RawMessage(data))
}
