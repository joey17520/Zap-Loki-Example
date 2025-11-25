package metrics

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// 定义指标变量
var (
	// HTTP 请求指标
	HttpRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "path", "status"},
	)

	HttpRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "path", "status"},
	)

	// 业务指标
	OrdersProcessed = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "orders_processed_total",
			Help: "Total number of processed orders",
		},
		[]string{"status"},
	)

	OrderAmount = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "order_amount",
			Help:    "Order amount distribution",
			Buckets: []float64{10, 50, 100, 200, 500, 1000},
		},
		[]string{"status"},
	)

	// 错误指标
	ErrorCounter = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "errors_total",
			Help: "Total number of errors by type",
		},
		[]string{"type"},
	)

	// 应用信息指标
	AppInfo = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "app_info",
			Help: "Application information",
		},
		[]string{"version", "environment"},
	)

	// 内存使用指标（模拟）
	MemoryUsage = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "memory_usage_bytes",
			Help: "Current memory usage in bytes",
		},
	)

	// Goroutine 数量
	GoRoutines = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "goroutines_total",
			Help: "Current number of goroutines",
		},
	)
)

// InitMetrics 初始化指标
func InitMetrics(serviceName string) {
	// 设置应用信息
	AppInfo.WithLabelValues("1.0.0", "development").Set(1)

	// 注意：使用 promauto.New* 函数创建的指标会自动注册到默认注册表
	// 不需要手动调用 prometheus.MustRegister
}

// GetHandler 返回 Prometheus metrics handler
func GetHandler() http.Handler {
	return promhttp.Handler()
}

// UpdateRuntimeMetrics 更新运行时指标（可在goroutine中调用）
func UpdateRuntimeMetrics() {
	// 这里可以添加更新运行时指标的逻辑
	// 例如：更新内存使用、Goroutine数量等
}
