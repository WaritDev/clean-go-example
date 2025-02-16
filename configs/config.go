package configs

import (
	"log"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Config struct {
	Port string `env:"PORT"`

	DBHost     string `env:"DB_HOST"`
	DBName     string `env:"DB_DATABASE"`
	DBUsername string `env:"DB_USERNAME"`
	DBPassword string `env:"DB_PASSWORD"`
	DBPort     string `env:"DB_PORT"`
	Schema     string `env:"SCHEMA"`

	JWTSecret     string `env:"JWT_SECRET"`
	JWTExpiration string `env:"JWT_EXPIRATION"`

	GoogleClientID     string `env:"GOOGLE_CLIENT_ID"`
	GoogleClientSecret string `env:"GOOGLE_CLIENT_SECRET"`
	RedirectURL        string `env:"REDIRECT_URL"`
	GoogleUserInfo     string `env:"GOOGLE_USER_INFO"`

	CORSAllowOrigins string `env:"CORS_ORIGIN"`

	S3 S3 `envPrefix:"S3_"`
}

type S3 struct {
	Endpoint   string `env:"ENDPOINT"`
	AccessKey  string `env:"ACCESS_KEY"`
	SecretKey  string `env:"SECRET_KEY"`
	UseSSL     bool   `env:"USE_SSL"`
	// BucketName string `env:"BUCKET_NAME"`
}

func NewConfig() *Config {
	// Load environment variables from .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found or error loading it. Falling back to system environment variables.")
	}

	config := &Config{}

	// Parse environment variables into the config struct
	if err := env.Parse(config); err != nil {
		log.Fatalln("Failed to parse environment variables into Config struct:", err)
	}

	return config
}
