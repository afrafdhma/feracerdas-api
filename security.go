package main

import (
	"net"
	"net/http"
	"net/url"
	"sync"
	"time"
)

type bucket struct {
	hits  int
	until time.Time
}

func guard(next http.Handler) http.Handler {
	var mu sync.Mutex
	clients := map[string]bucket{}
	nextSweep := time.Now().Add(time.Minute)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("X-Frame-Options", "DENY")
		if r.URL.Path == "/api/login" {
			w.Header().Set("Cache-Control", "no-store")
		}
		if origin := r.Header.Get("Origin"); origin != "" {
			u, err := url.Parse(origin)
			if err != nil || u.Host != r.Host || (u.Scheme != "http" && u.Scheme != "https") {
				send(w, 403, "Origin tidak diizinkan")
				return
			}
		}
		if r.URL.Path == "/api/login" && r.Method == "POST" {
			host, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				host = r.RemoteAddr
			}
			now := time.Now()
			mu.Lock()
			if !now.Before(nextSweep) {
				for k, b := range clients {
					if !now.Before(b.until) {
						delete(clients, k)
					}
				}
				nextSweep = now.Add(time.Minute)
			}
			b := clients[host]
			if !now.Before(b.until) {
				b = bucket{until: now.Add(time.Minute)}
			}
			blocked := b.hits >= 10 || (len(clients) >= 10000 && b.hits == 0)
			if !blocked {
				b.hits++
				clients[host] = b
			}
			mu.Unlock()
			if blocked {
				w.Header().Set("Retry-After", "60")
				send(w, 429, "Terlalu banyak percobaan masuk")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
