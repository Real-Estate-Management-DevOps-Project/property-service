package config

import (
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port              string
	CORSOrigin        string
	DBHost            string
	DBUser            string
	DBPassword        string
	DBName            string
	DBPort            string
	DBSSLMode         string
	UploadPath        string
	MaxFileSize       int
	AllowedImageTypes []string
	AllowedDocTypes   []string
	UserServiceURL    string
}

func LoadConfig() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	maxFileSize, _ := strconv.Atoi(getEnv("MAX_FILE_SIZE", "10485760"))

	return &Config{
		Port:              getEnv("PORT", "3000"),
		CORSOrigin:        getEnv("CORS_ORIGIN", "https://realestate.nirmalsavinda.online, https://stage-re.nirmalsavinda.online"),
		DBHost:            getEnv("DB_HOST", "localhost"),
		DBUser:            getEnv("DB_USER", "postgres"),
		DBPassword:        getEnv("DB_PASSWORD", ""),
		DBName:            getEnv("DB_NAME", "real_estate_properties"),
		DBPort:            getEnv("DB_PORT", "5432"),
		DBSSLMode:         getEnv("DB_SSLMODE", "disable"),
		UploadPath:        getEnv("UPLOAD_PATH", "./uploads"),
		MaxFileSize:       maxFileSize,
		AllowedImageTypes: strings.Split(getEnv("ALLOWED_IMAGE_TYPES", "image/jpeg,image/png"), ","),
		AllowedDocTypes:   strings.Split(getEnv("ALLOWED_DOC_TYPES", "application/pdf"), ","),
		UserServiceURL:    getEnv("USER_SERVICE_URL", "http://localhost:3000"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
