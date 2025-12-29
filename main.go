package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gorilla/mux"
	"go-microservice/handlers"
	"go-microservice/metrics"
	"go-microservice/services"
	"go-microservice/utils"

	"golang.org/x/time/rate"
)

func main() {
	userService := services.NewUserService()

	var integrationService *services.IntegrationService
	minioEndpoint := getEnv("MINIO_ENDPOINT", "localhost:9000")
	minioAccessKey := getEnv("MINIO_ACCESS_KEY", "minioadmin")
	minioSecretKey := getEnv("MINIO_SECRET_KEY", "minioadmin")
	minioBucket := getEnv("MINIO_BUCKET", "users")
	minioUseSSL := getEnv("MINIO_USE_SSL", "false") == "true"

	var err error
	integrationService, err = services.NewIntegrationService(
		minioEndpoint,
		minioAccessKey,
		minioSecretKey,
		minioBucket,
		minioUseSSL,
	)
	if err != nil {
		log.Printf("Warning: Failed to initialize MinIO integration service: %v", err)
		log.Println("Service will continue without S3 integration")
		integrationService = nil
	}

	// Инициализация обработчиков
	userHandler := handlers.NewUserHandler(userService, integrationService)
	integrationHandler := handlers.NewIntegrationHandler(integrationService)

	// Настройка роутера
	r := mux.NewRouter()

	// API маршруты
	api := r.PathPrefix("/api").Subrouter()
	
	// User routes
	api.HandleFunc("/users", userHandler.GetAllUsers).Methods("GET")
	api.HandleFunc("/users/{id:[0-9]+}", userHandler.GetUser).Methods("GET")
	api.HandleFunc("/users", userHandler.CreateUser).Methods("POST")
	api.HandleFunc("/users/{id:[0-9]+}", userHandler.UpdateUser).Methods("PUT")
	api.HandleFunc("/users/{id:[0-9]+}", userHandler.DeleteUser).Methods("DELETE")

	// Integration routes
	if integrationService != nil {
		api.HandleFunc("/integration/s3/{key:.*}", integrationHandler.GetFromS3).Methods("GET")
	}

	// Health check
	r.HandleFunc("/health", integrationHandler.HealthCheck).Methods("GET")

	// Metrics endpoint
	r.Handle("/metrics", metrics.MetricsHandler()).Methods("GET")

	// Применение middleware
	// Rate limiter: 1000 req/s с burst 100000 для стабильной работы под нагрузкой
	// Burst значительно увеличен для обработки пиковых нагрузок теста wrk -c500
	// При тесте с 12 потоками и 500 соединениями wrk генерирует ~6500 req/s
	// Большой burst позволяет обработать начальный всплеск запросов без блокировки,
	// после чего скорость стабилизируется на уровне ~1000 req/s
	rateLimiter := utils.NewRateLimiter(rate.Limit(1000), 100000)
	rateLimitMiddleware := utils.RateLimitMiddleware(rateLimiter)

	// Обертка для применения middleware ко всем маршрутам
	var handler http.Handler = r
	handler = rateLimitMiddleware(handler)
	handler = metrics.MetricsMiddleware(handler)

	// Настройка HTTP сервера для высокой производительности
	port := getEnv("PORT", "8080")
	server := &http.Server{
		Addr:         ":" + port,
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
		// Увеличиваем лимиты для высокой нагрузки
		MaxHeaderBytes: 1 << 20, // 1MB
	}
	
	log.Printf("Server starting on port %s", port)
	log.Printf("Metrics available at http://localhost:%s/metrics", port)
	log.Printf("Health check at http://localhost:%s/health", port)
	
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

// getEnv получает значение переменной окружения или возвращает значение по умолчанию
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

