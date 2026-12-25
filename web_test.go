package main

import (
	"net/http"
	"strings"
	"testing"
)

func TestDashboard(t *testing.T) {
	h := dashboard(http.NotFoundHandler())
	w := call(t, h, "GET", "/", "", 200)
	if !strings.Contains(w.Body.String(), "credentials") {
		t.Fatal("form login hilang")
	}
	call(t, h, "GET", "/dashboard.mjs", "", 200)
}
