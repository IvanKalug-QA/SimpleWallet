package configs

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port   string
	ConnDB string
}

func LoadConfig() *Config {
	err := godotenv.Load("config.env")
	if err != nil {
		log.Println("Error loading .env file, using default settiongs")
	}
	return &Config{
		Port:   os.Getenv("PORT"),
		ConnDB: os.Getenv("CONNECTION_DB"),
	}
}
