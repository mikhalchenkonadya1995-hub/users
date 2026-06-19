package main

import (
	"log"
	"net/http"
)

func main() {
	// Создаём маршрутизатор.
	mux := http.NewServeMux()

	// Регистрируем маршруты и связываем их с handlers.
	mux.HandleFunc("GET /users", getUsers)
	mux.HandleFunc("POST /users", createUser)

	mux.HandleFunc("GET /users/{id}", getUserByID)
	mux.HandleFunc("PUT /users/{id}", updateUser)
	mux.HandleFunc("DELETE /users/{id}", deleteUser)

	// Оборачиваем mux в CORS middleware.
	handler := corsMiddleware(mux)

	log.Println("Backend started on port 8080")

	// Запускаем HTTP-сервер.
	err := http.ListenAndServe(":8080", handler)
	if err != nil {
		log.Fatal(err)
	}
}