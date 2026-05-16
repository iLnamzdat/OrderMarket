package main

import (
	_ "GoCurs_OrderMarket/docs"
	"GoCurs_OrderMarket/internal/repository"
	"GoCurs_OrderMarket/internal/transport"
	"GoCurs_OrderMarket/internal/usecase"
	"log"
	"os"

	"github.com/jmoiron/sqlx"
)

// @title           Order Service API
// @version         1.0
// @description     API для создания, получения, оплаты и отмены заказов.
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.email  support@example.com

// @license.name  MIT
// @license.url   https://opensource.org/licenses/MIT

// @host      localhost:8080
// @BasePath  /
// @schemes   http
func main() {
	dbURL := os.Getenv("DATABASE_URL")

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	db, err := sqlx.Open("pgx", dbURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer func(db *sqlx.DB) {
		_ = db.Close()
	}(db)

	if err := db.Ping(); err != nil {
		log.Fatalf("Database ping failed: %v", err)
	}
	log.Println("Connected to database")

	orderRepo := repository.NewOrderPostgres(db)
	orderUseCase := usecase.NewOrderLogic(orderRepo)
	orderHandler := transport.NewOrderTransport(orderUseCase)

	router := transport.NewRouter(orderHandler)

	log.Printf("Starting server on :%s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
