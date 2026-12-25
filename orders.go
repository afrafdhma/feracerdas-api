package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"sort"
)

type orderItem struct {
	Product int64 `json:"product_id"`
	Units   int   `json:"units"`
}
type newOrder struct {
	Warehouse int64       `json:"warehouse_id"`
	Customer  int64       `json:"customer_id"`
	Items     []orderItem `json:"items"`
}

func operations(mux *http.ServeMux, db *sql.DB) {
	mux.HandleFunc("POST /api/stock", receiveStock(db))
	for _, table := range []string{"orders", "shipment", "stock"} {
		path := map[string]string{"shipment": "shipments", "orders": "orders", "stock": "stock"}[table]
		mux.HandleFunc("GET /api/"+path, func(w http.ResponseWriter, r *http.Request) {
			var result json.RawMessage
			err := db.QueryRowContext(r.Context(), "SELECT coalesce(json_agg(row_to_json(t) ORDER BY 1), '[]') FROM "+table+" t").Scan(&result)
			if err != nil {
				databaseError(w, err)
				return
			}
			send(w, 200, result)
		})
	}
	mux.HandleFunc("POST /api/orders", func(w http.ResponseWriter, r *http.Request) {
		var order newOrder
		if !decode(w, r, &order) {
			return
		}
		if len(order.Items) == 0 || order.Customer < 1 || order.Warehouse < 1 {
			send(w, 422, "Pesanan tidak lengkap")
			return
		}
		ctx := r.Context()
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			databaseError(w, err)
			return
		}
		defer tx.Rollback()
		var id int64
		err = tx.QueryRowContext(ctx, "INSERT INTO orders (customer_id,warehouse_id) VALUES($1,$2) RETURNING id", order.Customer, order.Warehouse).Scan(&id)
		if err != nil {
			databaseError(w, err)
			return
		}
		sort.Slice(order.Items, func(i, j int) bool { return order.Items[i].Product < order.Items[j].Product })
		for _, item := range order.Items {
			if item.Units <= 0 {
				send(w, 422, "Jumlah unit harus positif")
				return
			}
			ok, err := reserve(ctx, tx, order.Warehouse, item)
			if err != nil {
				databaseError(w, err)
				return
			}
			if !ok {
				send(w, 409, "Stok tidak mencukupi")
				return
			}
			_, err = tx.ExecContext(ctx, "INSERT INTO order_item VALUES ($1,$2,$3)", id, item.Product, item.Units)
			if err != nil {
				databaseError(w, err)
				return
			}
		}
		if err = tx.Commit(); err != nil {
			databaseError(w, err)
			return
		}
		send(w, 201, map[string]int64{"id": id})
	})
	mux.HandleFunc("POST /api/shipments", func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Vehicle  int64    `json:"vehicle_id"`
			Due      *string  `json:"due_at"`
			Distance *float64 `json:"distance_km"`
			Cost     *float64 `json:"cost_idr"`
			Orders   []int64  `json:"order_ids"`
		}
		if !decode(w, r, &input) {
			return
		}
		if len(input.Orders) == 0 {
			send(w, 422, "Pilih pesanan")
			return
		}
		ctx := r.Context()
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			databaseError(w, err)
			return
		}
		defer tx.Rollback()
		var id, warehouse int64
		err = tx.QueryRowContext(ctx, "INSERT INTO shipment(vehicle_id,warehouse_id,due_at,distance_km,cost_idr) SELECT id,warehouse_id,$2,$3,$4 FROM vehicle WHERE id=$1 RETURNING id,warehouse_id", input.Vehicle, input.Due, input.Distance, input.Cost).Scan(&id, &warehouse)
		if err != nil {
			databaseError(w, err)
			return
		}
		for _, order := range input.Orders {
			res, err := tx.ExecContext(ctx, "UPDATE orders SET status='assigned',shipment_id=$1 WHERE id=$2 AND warehouse_id=$3 AND status='new'", id, order, warehouse)
			if err != nil {
				databaseError(w, err)
				return
			}
			n, _ := res.RowsAffected()
			if n != 1 {
				send(w, 409, "Pesanan tidak tersedia")
				return
			}
		}
		if err = tx.Commit(); err != nil {
			databaseError(w, err)
			return
		}
		send(w, 201, map[string]int64{"id": id})
	})
	mux.HandleFunc("PATCH /api/shipments/{id}", func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Status string `json:"status"`
		}
		if !decode(w, r, &input) {
			return
		}
		prev, ok := map[string]string{"dispatched": "planned", "delivered": "dispatched"}[input.Status]
		if !ok {
			send(w, 409, "Transisi tidak sah")
			return
		}
		ctx := r.Context()
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			databaseError(w, err)
			return
		}
		defer tx.Rollback()
		var id int64
		err = tx.QueryRowContext(ctx, "UPDATE shipment SET status=$1, delivered_at=CASE WHEN $1='delivered' THEN now() ELSE NULL END WHERE id=$2 AND status=$3 RETURNING id", input.Status, r.PathValue("id"), prev).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			send(w, 409, "Transisi tidak sah")
			return
		}
		if err != nil {
			databaseError(w, err)
			return
		}
		_, err = tx.ExecContext(ctx, "UPDATE orders SET status=$1 WHERE shipment_id=$2", input.Status, id)
		if err != nil {
			databaseError(w, err)
			return
		}
		if err = tx.Commit(); err != nil {
			databaseError(w, err)
			return
		}
		w.WriteHeader(204)
	})
}
