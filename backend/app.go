package main

import (
	"log"
	"net/http"
)

func main() {
	db, err := connectDB()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	userRepository := NewUserRepository(db)
	// Создаём маршрутизатор.
	mux := http.NewServeMux()

	// Регистрируем маршруты и связываем их с handlers.
	mux.HandleFunc("GET /users", getUsers(userRepository))
    mux.HandleFunc("POST /users", createUser(userRepository))

    mux.HandleFunc("GET /users/{id}", getUserByID(userRepository))
    mux.HandleFunc("PUT /users/{id}", updateUser(userRepository))
    mux.HandleFunc("DELETE /users/{id}", deleteUser(userRepository))

	// Оборачиваем mux в CORS middleware.
	handler := corsMiddleware(mux)

	log.Println("Backend started on port 8080")

	// Запускаем HTTP-сервер.
	err = http.ListenAndServe(":8080", handler)
	if err != nil {
		log.Fatal(err)
	}
}