package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLoginLimitAndOrigin(t *testing.T) {
	h := guard(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(200) }))
	for i := 0; i < 10; i++ {
		call(t, h, "POST", "/api/login", "", 200)
	}
	call(t, h, "POST", "/api/login", "", 429)
	req := httptest.NewRequest("POST", "/api/orders", nil)
	req.Header.Set("Origin", "https://outside.example")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 403 {
		t.Fatal(w.Code)
	}
}
