package config

import (
    "log"
    "os"

    "github.com/joho/godotenv"
)

type Config struct {
    MongoURI string
    MongoDB  string
    Port     string
    JWTSecret string
}

func LoadConfig() *Config {
    err := godotenv.Load()
    if err != nil {
        log.Println("No .env file found")
    }

    return &Config{
        MongoURI: os.Getenv("MONGO_URI"),
        MongoDB:  os.Getenv("MONGO_DB"),
        Port:     os.Getenv("PORT"),
        JWTSecret: os.Getenv("JWT_SECRET"),
    }
}
