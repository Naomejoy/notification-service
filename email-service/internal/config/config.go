package config

import (
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Kafka    KafkaConfig
	SMTP     SMTPConfig
	Logger   LoggerConfig
	Auth     AuthConfig
}

type ServerConfig struct {
	Port    string
	Env     string
	Timeout int
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
}

type KafkaConfig struct {
	Brokers       []string
	Topic         string
	ConsumerGroup string
	WorkerCount   int
}

type SMTPConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	From     string
	TLS      bool
}

type LoggerConfig struct {
	Level string
	JSON  bool
}
type AuthConfig struct {
	APIKey string
}

var AppConfig Config

func LoadConfig() {
	_ = godotenv.Load()

	AppConfig = Config{
		Server: ServerConfig{
			Port:    getEnv("PORT"),
			Env:     getEnv("APP_ENV"),
			Timeout: mustAtoi(getEnv("SERVER_TIMEOUT")),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST"),
			Port:     getEnv("DB_PORT"),
			User:     getEnv("DB_USER"),
			Password: getEnv("DB_PASSWORD"),
			DBName:   getEnv("DB_NAME"),
			SSLMode:  getEnv("DB_SSL_MODE"),
		},
		Kafka: KafkaConfig{
			Brokers:       strings.Split(getEnv("KAFKA_BROKERS"), ","),
			Topic:         getEnv("KAFKA_TOPIC"),
			ConsumerGroup: getEnv("KAFKA_CONSUMER_GROUP"),
			WorkerCount:   mustAtoi(getEnv("WORKER_COUNT")),
		},
		SMTP: SMTPConfig{
			Host:     getEnv("SMTP_HOST"),
			Port:     mustAtoi(getEnv("SMTP_PORT")),
			User:     getEnv("SMTP_USER"),
			Password: getEnv("SMTP_PASSWORD"),
			From:     getEnv("SMTP_FROM"),
			TLS:      mustParseBool(getEnv("SMTP_TLS")),
		},
		Auth: AuthConfig{
			APIKey: getEnv("API_KEY"),
		},
		Logger: LoggerConfig{
			Level: getEnv("LOG_LEVEL"),
			JSON:  mustParseBool(getEnv("LOG_JSON")),
		},
	}
	log.Printf("✅ API Key loaded: %s***", AppConfig.Auth.APIKey[:5])
}

func getEnv(key string) string {
	value := os.Getenv(key)
	if value == "" {
		log.Fatalf("Environment variable %s is required but not set", key)
	}
	return value
}

func mustAtoi(value string) int {
	i, err := strconv.Atoi(value)
	if err != nil {
		log.Fatalf("Invalid integer value: %s", value)
	}
	return i
}

func mustParseBool(value string) bool {
	b, err := strconv.ParseBool(value)
	if err != nil {
		log.Fatalf("Invalid boolean value: %s", value)
	}
	return b
}
