package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/lib/pq"
)

type resource struct {
	table   string
	columns []string
}

var resources = map[string]resource{
	"warehouses": {"warehouse", []string{"name", "latitude", "longitude"}},
	"customers":  {"customer", []string{"name", "latitude", "longitude"}},
	"vehicles":   {"vehicle", []string{"warehouse_id", "plate", "capacity_kg", "capacity_m3"}},
	"products":   {"product", []string{"sku", "name", "weight_kg", "volume_m3"}},
}

func send(w http.ResponseWriter, code int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(value)
}

func decode(w http.ResponseWriter, r *http.Request, target any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 65536))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil || decoder.Decode(new(any)) != io.EOF {
		send(w, 400, "JSON tidak valid")
		return false
	}
	return true
}

func databaseError(w http.ResponseWriter, err error) {
	var pg *pq.Error
	switch {
	case errors.Is(err, sql.ErrNoRows):
		send(w, 404, "Data tidak ditemukan")
	case errors.As(err, &pg) && (pg.Code.Class() == "23" || pg.Code.Class() == "22"):
		send(w, 422, "Nilai atau relasi tidak valid")
	default:
		send(w, 500, "Operasi database gagal")
	}
}

func masterAPI(db *sql.DB, spec resource) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		id := r.PathValue("id")
		if id != "" {
			n, err := strconv.ParseInt(id, 10, 64)
			if err != nil || n < 1 {
				send(w, 400, "ID tidak valid")
				return
			}
		}
		var row json.RawMessage
		read := "SELECT row_to_json(t) FROM " + spec.table + " t"
		if r.Method == "GET" {
			if id == "" {
				rows, err := db.QueryContext(ctx, read+" ORDER BY id")
				if err != nil {
					databaseError(w, err)
					return
				}
				defer rows.Close()
				items := []json.RawMessage{}
				for rows.Next() {
					if err := rows.Scan(&row); err != nil {
						databaseError(w, err)
						return
					}
					items = append(items, append(json.RawMessage(nil), row...))
				}
				if err := rows.Err(); err != nil {
					databaseError(w, err)
					return
				}
				send(w, 200, items)
			} else if err := db.QueryRowContext(ctx, read+" WHERE id=$1", id).Scan(&row); err != nil {
				databaseError(w, err)
			} else {
				send(w, 200, row)
			}
			return
		}
		if r.Method == "DELETE" {
			var deleted int64
			if err := db.QueryRowContext(ctx, "DELETE FROM "+spec.table+" WHERE id=$1 RETURNING id", id).Scan(&deleted); err != nil {
				databaseError(w, err)
				return
			}
			w.WriteHeader(204)
			return
		}
		var input map[string]any
		if !decode(w, r, &input) {
			return
		}
		if len(input) != len(spec.columns) {
			send(w, 422, "Kolom tidak lengkap")
			return
		}
		args := []any{}
		marks := []string{}
		assignments := []string{}
		for i, col := range spec.columns {
			v := input[col]
			switch col {
			case "name", "sku", "plate":
				s, ok := v.(string)
				if !ok || strings.TrimSpace(s) == "" || len(s) > 256 {
					send(w, 422, "Teks tidak valid")
					return
				}
			default:
				if _, ok := v.(float64); !ok {
					send(w, 422, "Angka tidak valid")
					return
				}
			}
			args = append(args, v)
			mark := fmt.Sprintf("$%d", i+1)
			marks = append(marks, mark)
			assignments = append(assignments, col+"="+mark)
		}
		query := "INSERT INTO " + spec.table + " (" + strings.Join(spec.columns, ",") + ") VALUES (" + strings.Join(marks, ",") + ")"
		status := 201
		if id != "" {
			args = append(args, id)
			query = "UPDATE " + spec.table + " SET " + strings.Join(assignments, ",") + fmt.Sprintf(" WHERE id=$%d", len(args))
			status = 200
		}
		if err := db.QueryRowContext(ctx, query+" RETURNING row_to_json("+spec.table+".*)", args...).Scan(&row); err != nil {
			databaseError(w, err)
			return
		}
		send(w, status, row)
	}
}

func application(db *sql.DB) *http.ServeMux {
	mux := routes()
	operations(mux, db)
	mux.HandleFunc("GET /api/analytics", analytics)
	mux.HandleFunc("GET /api/planning", planning(db))
	mux.HandleFunc("POST /api/optimize", optimizeRoute)
	for path, spec := range resources {
		handler := masterAPI(db, spec)
		for _, pattern := range []string{"GET /api/" + path, "POST /api/" + path, "GET /api/" + path + "/{id}", "PUT /api/" + path + "/{id}", "DELETE /api/" + path + "/{id}"} {
			mux.HandleFunc(pattern, handler)
		}
	}
	return mux
}
