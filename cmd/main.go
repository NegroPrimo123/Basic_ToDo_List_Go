package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/mux"
	_ "github.com/lib/pq"

	"todo-app/internal/config"
	"todo-app/internal/handler"
	"todo-app/internal/repository"
	"todo-app/internal/service"
)

func main() {
	// Загрузка конфигурации
	cfg := config.Load()

	// Подключение к PostgreSQL
	connStr := cfg.GetDBConnString()
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// Проверка подключения
	err = db.Ping()
	if err != nil {
		log.Fatal("Database is not reachable:", err)
	}
	fmt.Println("Connected to PostgreSQL")

	// Инициализация слоёв

	// todo
	todoRepo := repository.NewTodoRepository(db)
	todoService := service.NewTodoService(todoRepo)
	todoHandler := handler.NewTodoHandler(todoService)

	// user
	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userService)

	// Настройка роутера
	r := mux.NewRouter()

	// Маршруты TODO
	r.HandleFunc("/todos", todoHandler.CreateTodo).Methods("POST")
	r.HandleFunc("/todos", todoHandler.GetAllTodos).Methods("GET")
	r.HandleFunc("/todos/get", todoHandler.GetTodoByID).Methods("GET")         // /todos/get?id=1
	r.HandleFunc("/todos", todoHandler.UpdateTodo).Methods("PUT")              // /todos?id=1
	r.HandleFunc("/todos", todoHandler.DeleteTodo).Methods("DELETE")           // /todos?id=1
	r.HandleFunc("/todos/toggle", todoHandler.ToggleComplete).Methods("PATCH") // /todos/toggle?id=1

	// Маршруты User
	r.HandleFunc("/users", userHandler.GetAllUsers).Methods("GET")     // Получение всех пользователей
	r.HandleFunc("/users", userHandler.CreateUser).Methods("POST")     // Создать пользователя
	r.HandleFunc("/users/get", userHandler.GetUserByID).Methods("GET") // Получить пользователя по ID
	r.HandleFunc("/users", userHandler.UpdateUser).Methods("PUT")      // Обновить пользователя
	r.HandleFunc("/users", userHandler.DeleteUser).Methods("DELETE")   // Удалить пользователя

	// Запуск сервера
	addr := ":" + cfg.ServerPort
	fmt.Printf("Server started on http://localhost%s\n", addr)
	log.Fatal(http.ListenAndServe(addr, r))
}
