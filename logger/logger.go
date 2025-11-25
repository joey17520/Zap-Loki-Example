package logger

import (
	"os"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Logger封装结构体
type Logger struct {
	*zap.SugaredLogger
	serviceName string
	environment string
}

// 创建新的日志记录器实例
func NewLogger(serviceName, environment, logLevel string) *Logger {
	// 设置日志级别
	level := getLogLevel(logLevel)

	// 编码器配置 - 定义日志输出格式
	encoderConfig := zapcore.EncoderConfig{
		TimeKey:        "ts",                          // 时间戳字段名
		LevelKey:       "level",                       // 级别字段名
		NameKey:        "logger",                      // 记录器名字段名
		CallerKey:      "caller",                      // 调用者字段名
		FunctionKey:    zapcore.OmitKey,               // 忽略函数名
		MessageKey:     "msg",                         // 消息字段名
		StacktraceKey:  "stacktrace",                  // 堆栈跟踪字段名
		LineEnding:     zapcore.DefaultLineEnding,     // 行结束符
		EncodeLevel:    zapcore.LowercaseLevelEncoder, // 级别编码器
		EncodeTime:     iso8601TimeEncoder,            // 时间编码器
		EncodeDuration: zapcore.StringDurationEncoder, // 持续时间编码器
		EncodeCaller:   zapcore.ShortCallerEncoder,    // 调用者编码器
	}

	// 核心配置 - 定义日志输出目的地和编码器
	core := zapcore.NewCore(
		zapcore.NewJSONEncoder(encoderConfig), // JSON编码器
		zapcore.AddSync(os.Stdout),            // 输出到Stdout
		level,                                 // 日志级别
	)

	// 创建zap记录器
	zapLogger := zap.New(core,
		zap.AddCaller(),      // 添加调用者信息
		zap.AddCallerSkip(1), // 跳过一层调用栈
	)

	// 创建带糖语法的记录器
	sugared := zapLogger.Sugar()

	// 返回自定义Logger实例
	return &Logger{
		SugaredLogger: sugared,
		serviceName:   serviceName,
		environment:   environment,
	}
}

// getLogLevel 将字符串日志级别转换为zapcore.Level
func getLogLevel(level string) zapcore.Level {
	switch level {
	case "debug":
		return zapcore.DebugLevel
	case "info":
		return zapcore.InfoLevel
	case "warn":
		return zapcore.WarnLevel
	case "error":
		return zapcore.ErrorLevel
	case "fatal":
		return zapcore.FatalLevel
	default:
		return zapcore.InfoLevel
	}
}

// iso8601TimeEncoder 自定义时间编码器，使用ISO8601格式
func iso8601TimeEncoder(t time.Time, enc zapcore.PrimitiveArrayEncoder) {
	// 使用Docker日志的外部时间戳，避免容器时间不正确的问题
	// 这是Windows Docker Desktop时间同步问题的解决方案
	enc.AppendString(t.UTC().Format("2006-01-02T15:04:05.000Z0700"))
}

// 结构化日志方法 - 为所有日志自动添加服务名和环境信息

// Debug 记录调试级别日志
func (l *Logger) Debug(msg string, keysAndValues ...interface{}) {
	keysAndValues = append(keysAndValues,
		"service", l.serviceName,
		"environment", l.environment,
	)
	l.SugaredLogger.Debugw(msg, keysAndValues...)
}

// Info 记录信息级别日志
func (l *Logger) Info(msg string, keysAndValues ...interface{}) {
	keysAndValues = append(keysAndValues,
		"service", l.serviceName,
		"environment", l.environment,
	)
	l.SugaredLogger.Infow(msg, keysAndValues...)
}

// Warn 记录警告级别日志
func (l *Logger) Warn(msg string, keysAndValues ...interface{}) {
	keysAndValues = append(keysAndValues,
		"service", l.serviceName,
		"environment", l.environment,
	)
	l.SugaredLogger.Warnw(msg, keysAndValues...)
}

// Error 记录错误级别日志
func (l *Logger) Error(msg string, keysAndValues ...interface{}) {
	keysAndValues = append(keysAndValues,
		"service", l.serviceName,
		"environment", l.environment,
	)
	l.SugaredLogger.Errorw(msg, keysAndValues...)
}

// Fatal 记录致命错误级别日志
func (l *Logger) Fatal(msg string, keysAndValues ...interface{}) {
	keysAndValues = append(keysAndValues,
		"service", l.serviceName,
		"environment", l.environment,
	)
	l.SugaredLogger.Fatalw(msg, keysAndValues...)
}
