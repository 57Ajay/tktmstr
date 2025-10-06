package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	PSQL  PsqlConfig
	JWT   JwtConfig
	REDIS RedisConfig
}

type PsqlConfig struct {
	Host     string
	Port     uint16
	User     string
	Password string
	DBName   string
	SSLMode  string
}

type JwtConfig struct {
	Secret string
	Expiry time.Duration
}

type RedisConfig struct {
	Host     string
	Port     uint16
	Password string
	DB       uint16
}

func LoadConfig() (*Config, error) {

	if err := godotenv.Load(); err != nil {
		fmt.Println("No .env file found, using environment variables")
	}

	psql := PsqlConfig{
		Host:     getEnv("DB_HOST", "localhost"),
		Port:     uint16(getEnv("DB_PORT", 5432)),
		User:     getEnv("DB_USER", "ajay"),
		Password: getEnv("DB_PASSWORD", "57ajay"),
		DBName:   getEnv("DB_NAME", "tktmstrdb"),
		SSLMode:  getEnv("DB_SSL_MODE", "disable"),
	}
	jwt := JwtConfig{
		Secret: getEnv("JWT_SECRET", "your-super-secret-jwt-key"),
		Expiry: getEnv("JWT_EXPIRY", 24*time.Hour),
	}
	redis := RedisConfig{
		Host:     getEnv("REDIS_HOST", "localhost"),
		Port:     uint16(getEnv("REDIS_PORT", 6379)),
		Password: getEnv("REDIS_PASSWORD", ""),
		DB:       uint16(getEnv("REDIS_DB", 0)),
	}

	config := &Config{
		PSQL:  psql,
		JWT:   jwt,
		REDIS: redis,
	}

	return config, nil

}

type EnvType interface {
	string | int | bool | time.Duration
}

func getEnv[T EnvType](key string, defaultValue T) T {
	value := os.Getenv(key)

	if value == "" {
		return defaultValue
	}

	switch any(defaultValue).(type) {
	case string:
		return any(value).(T)

	case int:
		i, err := strconv.Atoi(value)
		if err == nil {
			return any(i).(T)
		}
		return defaultValue

	case bool:
		b, err := strconv.ParseBool(value)
		if err == nil {
			return any(b).(T)
		}
		return defaultValue

	case float64:
		f, err := strconv.ParseFloat(value, 64)
		if err == nil {
			return any(f).(T)
		}
		return defaultValue
	}

	return defaultValue
}

func (d *PsqlConfig) GetDSN() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		d.Host, d.Port, d.User, d.Password, d.DBName, d.SSLMode)
}

func (r *RedisConfig) GetRedisAddr() string {
	return fmt.Sprintf("%s:%d", r.Host, r.Port)
}
