package main

import (
	"context"
	"database/sql"
	"net/http"
)

func reserve(ctx context.Context, tx *sql.Tx, warehouse int64, item orderItem) (bool, error) {
	result, err := tx.ExecContext(ctx, "UPDATE stock SET units=units-$3 WHERE warehouse_id=$1 AND product_id=$2 AND units >= $3", warehouse, item.Product, item.Units)
	if err != nil {
		return false, err
	}
	count, err := result.RowsAffected()
	return count == 1, err
}

func receiveStock(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Warehouse int64 `json:"warehouse_id"`
			Product   int64 `json:"product_id"`
			Units     int   `json:"units"`
		}
		if !decode(w, r, &input) {
			return
		}
		if input.Units <= 0 {
			send(w, 422, "Jumlah penerimaan harus positif")
			return
		}
		var balance int
		err := db.QueryRowContext(r.Context(), "INSERT INTO stock VALUES ($1,$2,$3) ON CONFLICT(warehouse_id,product_id) DO UPDATE SET units=stock.units+excluded.units RETURNING units", input.Warehouse, input.Product, input.Units).Scan(&balance)
		if err != nil {
			databaseError(w, err)
			return
		}
		send(w, 200, map[string]int{"units": balance})
	}
}
