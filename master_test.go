package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func testDatabase(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	schema := fmt.Sprintf("kc_test_%d", time.Now().UnixNano())
	if _, err = db.Exec("CREATE SCHEMA " + schema + "; SET search_path TO " + schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Exec("DROP SCHEMA " + schema + " CASCADE"); db.Close() })
	migration, err := os.ReadFile("../db/001_up.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(string(migration)); err != nil {
		t.Fatal(err)
	}
	auth, err := os.ReadFile("../db/002_up.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(string(auth)); err != nil {
		t.Fatal(err)
	}
	kpi, err := os.ReadFile("../db/003_up.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(string(kpi)); err != nil {
		t.Fatal(err)
	}
	return db
}

func call(t *testing.T, h http.Handler, method, path, body string, code int) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
	if w.Code != code {
		t.Fatalf("%s %s: got %d: %s", method, path, w.Code, w.Body.String())
	}
	return w
}

func TestMasterCRUD(t *testing.T) {
	h := application(testDatabase(t))
	for _, tc := range []struct{ path, body string }{
		{"warehouses", `{"name":"Gudang","latitude":-7,"longitude":112}`},
		{"customers", `{"name":"Ayu","latitude":-7,"longitude":112}`},
		{"products", `{"name":"Teh","sku":"T","weight_kg":1,"volume_m3":0.01}`},
		{"vehicles", `{"plate":"L123","warehouse_id":1,"capacity_kg":500,"capacity_m3":3}`},
	} {
		path := "/api/" + tc.path
		call(t, h, "POST", path, "{}", 422)
		created := call(t, h, "POST", path, tc.body, 201)
		var obj struct{ ID int }
		if err := json.Unmarshal(created.Body.Bytes(), &obj); err != nil {
			t.Fatal(err)
		}
		item := fmt.Sprintf("%s/%d", path, obj.ID)
		call(t, h, "GET", item, "", 200)
		call(t, h, "GET", path, "", 200)
		call(t, h, "PUT", item, tc.body, 200)
		if tc.path != "warehouses" {
			call(t, h, "DELETE", item, "", 204)
			call(t, h, "GET", item, "", 404)
		}
	}
	call(t, h, "DELETE", "/api/warehouses/1", "", 204)
}
