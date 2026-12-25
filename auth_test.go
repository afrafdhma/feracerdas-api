package main

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
)

func TestRoles(t *testing.T) {
	db := testDatabase(t)
	h := secured(db)
	call(t, h, "GET", "/api/customers", "", 401)
	for _, role := range []string{"admin", "dispatcher", "kurir"} {
		if err := addUser(db, role, "test-password-123", role); err != nil {
			t.Fatal(err)
		}
		rec := call(t, h, "POST", "/api/login", `{"username":"`+role+`","password":"test-password-123"}`, 200)
		var session map[string]string
		json.Unmarshal(rec.Body.Bytes(), &session)
		for _, path := range []string{"/api/shipments", "/api/customers"} {
			req := httptest.NewRequest("GET", path, nil)
			req.Header.Set("Authorization", "Bearer "+session["token"])
			w := httptest.NewRecorder()
			h.ServeHTTP(w, req)
			expected := 200
			if role == "kurir" && path == "/api/customers" {
				expected = 403
			}
			if w.Code != expected {
				t.Fatal(role, path, w.Code)
			}
		}
	}
	if allowed("dispatcher", "DELETE", "/api/products/1") {
		t.Fatal("dispatcher dapat menghapus produk")
	}
}
