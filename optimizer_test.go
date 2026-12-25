package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOptimizerUnavailable(t *testing.T) {
	s := httptest.NewServer(http.NotFoundHandler())
	s.Close()
	t.Setenv("OPTIMIZER_URL", s.URL)
	h := application(nil)
	call(t, h, "POST", "/api/optimize", "{}", 503)
	call(t, h, "GET", "/health", "", 200)
}
