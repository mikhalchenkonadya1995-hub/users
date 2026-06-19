package main

import "net/http"

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Разрешаем браузеру обращаться к backend с frontend.
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:3000")

		// Разрешённые HTTP-методы.
		w.Header().Set(
			"Access-Control-Allow-Methods",
			"GET, POST, PUT, DELETE, OPTIONS",
		)

		// Разрешаем отправлять JSON.
		w.Header().Set(
			"Access-Control-Allow-Headers",
			"Content-Type",
		)

		// OPTIONS — предварительный запрос браузера.
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		// Передаём обычный запрос дальше в mux.
		next.ServeHTTP(w, r)
	})
}