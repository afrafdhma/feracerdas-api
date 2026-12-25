package main

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"errors"
	"golang.org/x/crypto/bcrypt"
	"net/http"
	"strings"
)

func addUser(db *sql.DB, name, password, role string) error {
	if len(password) < 12 || len(password) > 72 || strings.TrimSpace(name) == "" {
		return errors.New("nama dan kata sandi 12–72 byte diperlukan")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	_, err = db.Exec("INSERT INTO app_user VALUES($1,$2,$3)", name, string(hash), role)
	return err
}

func allowed(role, method, path string) bool {
	if role == "admin" {
		return true
	}
	if role == "dispatcher" {
		return method == "GET" || path == "/api/orders" || path == "/api/shipments" || strings.HasPrefix(path, "/api/shipments/") || path == "/api/optimize"
	}
	return role == "kurir" && ((method == "GET" && path == "/api/shipments") || (method == "PATCH" && strings.HasPrefix(path, "/api/shipments/")))
}

func secured(db *sql.DB) http.Handler {
	mux := application(db)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health" {
			mux.ServeHTTP(w, r)
			return
		}
		if r.URL.Path == "/api/login" && r.Method == "POST" {
			var login struct {
				Username string `json:"username"`
				Password string `json:"password"`
			}
			if !decode(w, r, &login) {
				return
			}
			var hash, role string
			err := db.QueryRowContext(r.Context(), "SELECT password_hash, role FROM app_user WHERE username=$1", login.Username).Scan(&hash, &role)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				databaseError(w, err)
				return
			}
			if err != nil || bcrypt.CompareHashAndPassword([]byte(hash), []byte(login.Password)) != nil {
				send(w, 401, "Login gagal")
				return
			}
			var nonce [32]byte
			if _, err := rand.Read(nonce[:]); err != nil {
				send(w, 500, "Gagal membuat sesi")
				return
			}
			token := base64.RawURLEncoding.EncodeToString(nonce[:])
			digest := sha256.Sum256([]byte(token))
			_, err = db.ExecContext(r.Context(), "INSERT INTO session_token VALUES($1,$2,now()+interval '8 hours')", digest[:], login.Username)
			if err != nil {
				databaseError(w, err)
				return
			}
			send(w, 200, map[string]string{"token": token, "role": role})
			return
		}
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || token == "" {
			send(w, 401, "Login diperlukan")
			return
		}
		digest := sha256.Sum256([]byte(token))
		var role string
		err := db.QueryRowContext(r.Context(), "SELECT role FROM session_token JOIN app_user USING(username) WHERE digest=$1 AND expires>now()", digest[:]).Scan(&role)
		if errors.Is(err, sql.ErrNoRows) {
			send(w, 401, "Sesi tidak valid")
			return
		}
		if err != nil {
			databaseError(w, err)
			return
		}
		if !allowed(role, r.Method, r.URL.Path) {
			send(w, 403, "Akses ditolak")
			return
		}
		mux.ServeHTTP(w, r)
	})
}
