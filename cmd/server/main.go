package main

import (
	httpHandler "clean-http-server/internal/handler/http"
	"clean-http-server/internal/middleware"
	"clean-http-server/internal/repository"
	"clean-http-server/internal/service"
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/lib/pq"
)

const (
	jwtSecret = "my-secret-key-change-it-in-production"
)

func main() {
	// Подключение к PostgreSQL
	connStr := "host=localhost port=5433 user=postgres password=postgres dbname=clean_http_db sslmode=disable"
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Проверка подключения к БД
	if err := db.Ping(); err != nil {
		log.Fatalf("Database ping failed: %v", err)
	}
	log.Println("Database connected successfully")

	// Инициализация репозиториев
	testRepo := repository.NewTestRepository()
	postgresRepo := repository.NewPostgresRepository(db)
	userRepo := repository.NewUserRepository(db)
	orderRepo := repository.NewOrderRepository(db)

	// Инициализация сервисов
	testService := service.NewTestService(testRepo)
	dbService := service.NewDBService(postgresRepo)
	authService := service.NewAuthService(userRepo, jwtSecret)
	orderService := service.NewOrderService(orderRepo)

	// Инициализация хэндлеров
	testHandler := httpHandler.NewTestHandler(testService)
	dbTestHandler := httpHandler.NewDBTestHandler(dbService)
	authHandler := httpHandler.NewAuthHandler(authService)
	orderHandler := httpHandler.NewOrderHandler(orderService)

	// Инициализация middleware
	authMiddleware := middleware.NewAuthMiddleware(jwtSecret)

	// Роутинг
	mux := http.NewServeMux()

	// Публичные эндпоинты (без авторизации)
	mux.HandleFunc("/test", testHandler.HandleTest)
	mux.HandleFunc("/dbtest", dbTestHandler.HandleDBTest)
	mux.HandleFunc("/register", authHandler.HandleRegister)
	mux.HandleFunc("/login", authHandler.HandleLogin)

	// Защищённые эндпоинты (требуют JWT)
	mux.HandleFunc("/orders", authMiddleware.Authenticate(orderHandler.HandleGetOrders))
	mux.HandleFunc("/orders/create", authMiddleware.Authenticate(orderHandler.HandleCreateOrder))

	server := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	serverErrors := make(chan error, 1)

	go func() {
		log.Printf("Server is starting on %s", server.Addr)
		serverErrors <- server.ListenAndServe()
	}()

	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM, syscall.SIGINT)

	select {
	case err := <-serverErrors:
		log.Fatalf("Error starting server: %v", err)

	case sig := <-shutdown:
		log.Printf("Received signal: %v. Starting graceful shutdown...", sig)

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			server.Close()
			log.Fatalf("Could not gracefully shutdown the server: %v", err)
		}

		log.Println("Server stopped gracefully")
	}

	fmt.Println("Server exited")
}
