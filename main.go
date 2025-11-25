package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"os"
	"time"

	"github.com/joey17520/loki-demo/logger"
	"github.com/joey17520/loki-demo/metrics"
)

// 配置结构体
type Config struct {
	ServiceName string `json:"service_name"`
	Environment string `json:"environment"`
	LogLevel    string `json:"log_level"`
	RedisURL    string `json:"redis_url"`
}

func main() {
	// 加载配置
	cfg := loadConfig()

	// 初始化日志记录器
	log := logger.NewLogger(cfg.ServiceName, cfg.Environment, cfg.LogLevel)

	// 注意：指标已通过 promauto 自动注册，无需手动初始化

	// 设置随机种子
	rand.Seed(time.Now().UnixNano())

	// 注册HTTP路由
	mux := http.NewServeMux()
	mux.HandleFunc("/health", healthHandler(log))
	mux.HandleFunc("/api/users/", userHandler(log))
	mux.HandleFunc("/api/orders/", orderHandler(log))
	mux.HandleFunc("/simulate/error", errorHandler(log))
	mux.Handle("/metrics", metrics.GetHandler()) // Prometheus 指标端点

	// 启动HTTP服务器
	serverAddr := ":8080"
	log.Info("starting_server",
		"server_addr", serverAddr,
		"service_name", cfg.ServiceName,
		"environment", cfg.Environment,
	)

	server := &http.Server{
		Addr:         serverAddr,
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	if err := server.ListenAndServe(); err != nil {
		log.Fatal("server_start_failed", "error", err)
	}
}

// 加载配置
func loadConfig() Config {
	serviceName := os.Getenv("SERVICE_NAME")
	if serviceName == "" {
		serviceName = "unknown-service"
	}

	environment := os.Getenv("ENVIRONMENT")
	if environment == "" {
		environment = "development"
	}

	logLevel := os.Getenv("LOG_LEVEL")
	if logLevel == "" {
		logLevel = "info"
	}

	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		redisURL = "localhost:6379"
	}

	return Config{
		ServiceName: serviceName,
		Environment: environment,
		LogLevel:    logLevel,
		RedisURL:    redisURL,
	}
}

// 健康检查处理器
func healthHandler(log *logger.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// 记录指标
		metrics.HttpRequestsTotal.WithLabelValues(r.Method, r.URL.Path, "200").Inc()

		// 模拟一些处理时间
		processingTime := time.Duration(rand.Intn(50)) * time.Millisecond
		time.Sleep(processingTime)

		response := map[string]interface{}{
			"status":    "healthy",
			"timestamp": time.Now().UTC(),
			"service":   os.Getenv("SERVICE_NAME"),
			"version":   "1.0.0",
		}

		duration := time.Since(start)

		// 记录响应时间指标
		metrics.HttpRequestDuration.WithLabelValues(r.Method, r.URL.Path, "200").Observe(duration.Seconds())

		// 记录访问日志
		log.Info("health_check",
			"method", r.Method,
			"path", r.URL.Path,
			"status_code", 200,
			"response_time_ms", duration.Milliseconds(),
			"user_agent", r.UserAgent(),
			"client_ip", getClientIP(r),
		)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}
}

// 用户API处理器
func userHandler(log *logger.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// 从URL路径提取用户ID
		userID := "unknown"
		if len(r.URL.Path) > 11 {
			userID = r.URL.Path[11:] // 跳过 "/api/users/"
		}

		// 模拟业务逻辑处理时间
		processingTime := time.Duration(50+rand.Intn(100)) * time.Millisecond
		time.Sleep(processingTime)

		// 10%的概率模拟错误
		if rand.Float32() < 0.1 {
			statusCode := "500"

			// 记录错误指标
			metrics.HttpRequestsTotal.WithLabelValues(r.Method, r.URL.Path, statusCode).Inc()
			metrics.HttpRequestDuration.WithLabelValues(r.Method, r.URL.Path, statusCode).Observe(time.Since(start).Seconds())

			log.Error("user_not_found",
				"method", r.Method,
				"path", r.URL.Path,
				"user_id", userID,
				"status_code", 500,
				"response_time_ms", time.Since(start).Milliseconds(),
				"error", "user not found in database",
			)

			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{
				"error": "User not found",
			})
			return
		}

		// 成功响应
		statusCode := "200"
		metrics.HttpRequestsTotal.WithLabelValues(r.Method, r.URL.Path, statusCode).Inc()
		metrics.HttpRequestDuration.WithLabelValues(r.Method, r.URL.Path, statusCode).Observe(time.Since(start).Seconds())

		userData := map[string]interface{}{
			"id":      userID,
			"name":    fmt.Sprintf("User %s", userID),
			"email":   fmt.Sprintf("user%s@example.com", userID),
			"created": time.Now().Add(-time.Duration(rand.Intn(365)) * 24 * time.Hour),
		}

		duration := time.Since(start)

		// 记录成功日志
		log.Info("user_retrieved",
			"method", r.Method,
			"path", r.URL.Path,
			"user_id", userID,
			"status_code", 200,
			"response_time_ms", duration.Milliseconds(),
			"processing_time_ms", processingTime.Milliseconds(),
			"user_agent", r.UserAgent(),
		)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(userData)
	}
}

// 订单API处理器
func orderHandler(log *logger.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// 从URL路径提取订单ID
		orderID := "unknown"
		if len(r.URL.Path) > 13 {
			orderID = r.URL.Path[13:] // 跳过 "/api/orders/"
		}

		// 模拟订单处理时间
		processingTime := time.Duration(80+rand.Intn(150)) * time.Millisecond
		time.Sleep(processingTime)

		// 5%的概率模拟服务器错误
		if rand.Float32() < 0.05 {
			statusCode := "503"

			metrics.HttpRequestsTotal.WithLabelValues(r.Method, r.URL.Path, statusCode).Inc()
			metrics.HttpRequestDuration.WithLabelValues(r.Method, r.URL.Path, statusCode).Observe(time.Since(start).Seconds())

			log.Error("database_connection_failed",
				"method", r.Method,
				"path", r.URL.Path,
				"order_id", orderID,
				"status_code", 503,
				"response_time_ms", time.Since(start).Milliseconds(),
				"error", "database connection timeout",
				"retry_count", 3,
			)

			w.WriteHeader(http.StatusServiceUnavailable)
			json.NewEncoder(w).Encode(map[string]string{
				"error": "Service temporarily unavailable",
			})
			return
		}

		// 成功响应
		statusCode := "200"
		metrics.HttpRequestsTotal.WithLabelValues(r.Method, r.URL.Path, statusCode).Inc()
		metrics.HttpRequestDuration.WithLabelValues(r.Method, r.URL.Path, statusCode).Observe(time.Since(start).Seconds())

		orderAmount := rand.Float64() * 1000
		orderStatus := []string{"pending", "shipped", "delivered"}[rand.Intn(3)]

		// 记录业务指标
		metrics.OrderAmount.WithLabelValues(orderStatus).Observe(orderAmount)
		metrics.OrdersProcessed.WithLabelValues(orderStatus).Inc()

		orderData := map[string]interface{}{
			"id":         orderID,
			"user_id":    fmt.Sprintf("user%d", rand.Intn(1000)),
			"amount":     orderAmount,
			"status":     orderStatus,
			"created_at": time.Now().Add(-time.Duration(rand.Intn(30)) * time.Hour),
		}

		duration := time.Since(start)

		// 记录成功日志
		log.Info("order_retrieved",
			"method", r.Method,
			"path", r.URL.Path,
			"order_id", orderID,
			"status_code", 200,
			"response_time_ms", duration.Milliseconds(),
			"order_amount", orderData["amount"],
			"order_status", orderData["status"],
		)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(orderData)
	}
}

// 错误模拟处理器
func errorHandler(log *logger.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		errorTypes := []string{
			"authentication_failed",
			"authorization_denied",
			"validation_error",
			"rate_limit_exceeded",
			"resource_not_found",
			"internal_server_error",
		}

		errorType := errorTypes[rand.Intn(len(errorTypes))]
		statusCode := "400"

		// 记录指标
		metrics.HttpRequestsTotal.WithLabelValues(r.Method, r.URL.Path, statusCode).Inc()
		metrics.HttpRequestDuration.WithLabelValues(r.Method, r.URL.Path, statusCode).Observe(time.Since(start).Seconds())
		metrics.ErrorCounter.WithLabelValues(errorType).Inc()

		log.Warn("simulated_error",
			"method", r.Method,
			"path", r.URL.Path,
			"error_type", errorType,
			"status_code", 400,
			"response_time_ms", time.Since(start).Milliseconds(),
			"client_ip", getClientIP(r),
			"user_agent", r.UserAgent(),
			"retry_after", rand.Intn(60),
		)

		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"error":   "Simulated error for testing",
			"type":    errorType,
			"message": "This is a simulated error for monitoring testing purposes",
		})
	}
}

// 获取客户端IP
func getClientIP(r *http.Request) string {
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		return forwarded
	}
	return r.RemoteAddr
}
