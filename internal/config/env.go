package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

func ENVLoad() {
	env := os.Getenv("APP_ENV")
	var file string
	switch env {
	case "prod":
		file = ".env." + env
	case "stag":
		file = ".env." + env
	default:
		file = ".env"
	}

	if err := godotenv.Load(file); err != nil {
		log.Fatal("env error: ", err)
	}
}
