package config

import "os"

// Config 集中保存课堂 demo 需要的运行参数。
// 这里故意只保留最关键的字段，便于把“配置管理的最小价值”讲清楚。
type Config struct {
	AppPort string
	AppEnv  string
	GinMode string

	MySQLHost     string
	MySQLPort     string
	MySQLUser     string
	MySQLPassword string
	MySQLDatabase string

	OTELServiceName          string
	OTELExporterOTLPEndpoint string
}

// Load 从环境变量中读取配置，并在缺省时给出课堂可用的默认值。
// 这样即使学生本地没有额外准备配置中心，也能直接跑起来。
func Load() Config {
	return Config{
		AppPort: getEnv("APP_PORT", "8080"),
		AppEnv:  getEnv("APP_ENV", "local"),
		GinMode: getEnv("GIN_MODE", "debug"),

		MySQLHost:     getEnv("MYSQL_HOST", "mysql"),
		MySQLPort:     getEnv("MYSQL_PORT", "3306"),
		MySQLUser:     getEnv("MYSQL_USER", "demo"),
		MySQLPassword: getEnv("MYSQL_PASSWORD", "demo123"),
		MySQLDatabase: getEnv("MYSQL_DATABASE", "observability_demo"),

		OTELServiceName:          getEnv("OTEL_SERVICE_NAME", "ops-observe-demo"),
		OTELExporterOTLPEndpoint: getEnv("OTEL_EXPORTER_OTLP_ENDPOINT", "jaeger:4318"),
	}
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}
