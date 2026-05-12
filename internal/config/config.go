package config

import (
	"fmt"
	"os"
)

// Config - структура хранящая все параметры конфигурации приложения:
// - параметры подключения к базе данных
// - порт на котором будет запущен сервер
type Config struct {
	DBhost     string
	DBport     string
	DBuser     string
	DBpassword string
	DBname     string
	ServerPort string
}

// New - функци которая создает и возвращает новый экземпляр структуры Config.
// Значения полей берутся из переменных окружения, а если они не заданы берутся параметры по умолчанию
func New() *Config {
	return &Config{
		DBhost:     getenv("DB_HOST", "localhost"),
		DBport:     getenv("DB_PORT", "5432"),
		DBuser:     getenv("DB_USER", "postgres"),
		DBpassword: getenv("DB_PASSWORD", "postgres"),
		DBname:     getenv("DB_NAME", "bank_card_test"),
		ServerPort: getenv("SERVER_PORT", "8080"),
	}
}

// DBConfig - метод который формирует и возвращает строку подключения к базе данных
func (c *Config) DBConfig() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		c.DBhost, c.DBport, c.DBuser, c.DBpassword, c.DBname,
	)
}

// ServerConfig - метод который формирует и возвращает строку адреса для подключения к серверу
func (c *Config) ServerConfig() string {
	return ":" + c.ServerPort
}

// getenv - впомогательная функция для получения значений из перемнных окружения
func getenv(key, defaultValue string) string {
	cfg := os.Getenv(key)
	if cfg == "" {
		return defaultValue
	}

	return cfg
}
