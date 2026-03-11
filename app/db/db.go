package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

var Db *sql.DB

type Config struct {
	Host     string
	User     string
	Password string
	DBName   string
	SSLMode  string
	Port     string
}

func LoadConfig() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found")
	}

	return &Config{
		Host:     getEnv("DATABASE_HOST", "localhost"),
		User:     getEnv("DATABASE_USER", "postgres"),
		Password: getEnv("DATABASE_PASSWORD", "admin"),
		DBName:   getEnv("DATABASE_NAME", "gotest"),
		SSLMode:  getEnv("DATABASE_SSLMODE", "disable"),
		Port:     getEnv("DATABASE_PORT", "5432"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func Connect() error {
	config := LoadConfig()

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		config.Host, config.Port, config.User, config.Password, config.DBName, config.SSLMode,
	)

	var err error
	Db, err = sql.Open("postgres", dsn)
	if err != nil {
		return fmt.Errorf("failed to open database connection: %w", err)
	}

	Db.SetMaxOpenConns(25)
	Db.SetMaxIdleConns(5)
	Db.SetConnMaxLifetime(5 * time.Minute)

	if err = Db.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	log.Println("Successfully connected to database")
	return nil
}

func Init() error {
	return Connect()
}

func Close() error {
	if Db != nil {
		return Db.Close()
	}
	return nil
}

func GetDB() *sql.DB {
	return Db
}
