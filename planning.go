package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
)

func planning(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var result json.RawMessage
		err := db.QueryRowContext(r.Context(), `SELECT coalesce(json_agg(t ORDER BY id),'[]') FROM (
 SELECT o.id,o.warehouse_id,c.name,c.latitude,c.longitude,sum(i.units*p.weight_kg) kg,sum(i.units*p.volume_m3) m3
 FROM orders o JOIN customer c ON c.id=o.customer_id JOIN order_item i ON i.order_id=o.id JOIN product p ON p.id=i.product_id
 WHERE o.status='new' GROUP BY o.id,c.id) t`).Scan(&result)
		if err != nil {
			databaseError(w, err)
			return
		}
		send(w, 200, result)
	}
}
