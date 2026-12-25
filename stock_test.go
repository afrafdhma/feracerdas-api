package main

import (
	"database/sql"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
)

func TestCompetingOrders(t *testing.T) {
	setup := testDatabase(t)
	var schema string
	if err := setup.QueryRow("SELECT current_schema()").Scan(&schema); err != nil {
		t.Fatal(err)
	}
	_, err := setup.Exec(`INSERT INTO warehouse(name,latitude,longitude) VALUES ('W',0,0);
 INSERT INTO customer(name,latitude,longitude) VALUES ('C',0,0);
 INSERT INTO product(name,sku,weight_kg,volume_m3) VALUES ('P','P',1,1);`)
	if err != nil {
		t.Fatal(err)
	}
	dsn := os.Getenv("DATABASE_URL")
	if strings.Contains(dsn, "://") {
		u, err := url.Parse(dsn)
		if err != nil {
			t.Fatal(err)
		}
		q := u.Query()
		q.Set("search_path", schema)
		u.RawQuery = q.Encode()
		dsn = u.String()
	} else {
		dsn += " search_path=" + schema
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	h := application(db)
	call(t, h, "POST", "/api/stock", `{"warehouse_id":1,"product_id":1,"units":1}`, 200)
	start := make(chan struct{})
	results := make(chan int, 2)
	for i := 0; i < 2; i++ {
		go func() {
			<-start
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("POST", "/api/orders", strings.NewReader(`{"warehouse_id":1,"customer_id":1,"items":[{"product_id":1,"units":1}]}`)))
			results <- w.Code
		}()
	}
	close(start)
	counts := map[int]int{}
	counts[<-results]++
	counts[<-results]++
	var units, orders int
	if err := setup.QueryRow("SELECT units,(SELECT count(*) FROM orders) FROM stock").Scan(&units, &orders); err != nil {
		t.Fatal(err)
	}
	if counts[201] != 1 || counts[409] != 1 || units != 0 || orders != 1 {
		t.Fatal(counts, units, orders)
	}
}
