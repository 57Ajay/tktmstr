package config

import (
	"fmt"
	"github.com/joho/godotenv"
	"os"
	"strconv"
)

type Config struct {
	PSQL PsqlConfig
}

type PsqlConfig struct {
	Host     string
	Port     uint16
	User     string
	Password string
	DBName   string
	SSLMode  string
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

	config := &Config{
		PSQL: psql,
	}

	return config, nil

}

type EnvType interface {
	string | int | bool | float64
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
