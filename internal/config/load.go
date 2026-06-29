package config

import (
	"fmt"
	"os"
	"strconv"

	"gopkg.in/yaml.v3"
)

const (
	configEnv      = "APP_CONFIG_PATH"
	configFileName = "config.yaml"
	serverAddress  = "SERVER_ADDRESS"
	metricsAddress = "METRICS_ADDRESS"
	mySQLDSN       = "MYSQL_DSN"
	redisAddress   = "REDIS_ADDRESS"
	redisPassword  = "REDIS_PASSWORD"
	JWTSecret      = "JWT_SECRET"
	rateLimitRPM   = "RATE_LIMIT_REQUESTS_PER_MINUTE"
)

func Load(path string) (Config, error) {
	if path == "" {
		path = getEnv(configEnv, configFileName)
	}

	cfg := defaultConfig()

	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config %s: %w", path, err)
	}

	if err = yaml.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse config %s: %w", path, err)
	}

	applyEnv(&cfg)

	if err = validate(cfg); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func applyEnv(cfg *Config) {
	cfg.Server.Address = getEnv(serverAddress, cfg.Server.Address)
	cfg.Server.MetricsAddress = getEnv(metricsAddress, cfg.Server.MetricsAddress)
	cfg.MySQL.DSN = getEnv(mySQLDSN, cfg.MySQL.DSN)
	cfg.Redis.Address = getEnv(redisAddress, cfg.Redis.Address)
	cfg.Redis.Password = getEnv(redisPassword, cfg.Redis.Password)
	cfg.JWT.Secret = getEnv(JWTSecret, cfg.JWT.Secret)

	if value := os.Getenv(rateLimitRPM); value != "" {
		if parsed, err := strconv.Atoi(value); err == nil {
			cfg.RateLimit.RequestsPerMinute = parsed
		}
	}
}

func validate(cfg Config) error {
	if cfg.MySQL.DSN == "" {
		return fmt.Errorf("mysql dsn is required")
	}
	if cfg.JWT.Secret == "" {
		return fmt.Errorf("jwt secret is required")
	}
	if cfg.RateLimit.RequestsPerMinute <= 0 {
		return fmt.Errorf("rate_limit.requests_per_minute must be positive")
	}

	return nil
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}
