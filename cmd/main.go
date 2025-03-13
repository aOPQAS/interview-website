package main

import (
	"fmt"

	"github.com/BackendTigr/Backend2/config"
	"github.com/BackendTigr/Backend2/pkg/log"
	"github.com/caarlos0/env/v8"
	"github.com/joho/godotenv"
	"go.uber.org/zap"
)

func main() {
	log.Info("loading config...")

	if err := godotenv.Load(".env"); err != nil {
		log.Info("failed to load .env file, using default settings", zap.Error(err))
	}

	cfg := config.NewConfig()
	if err := env.Parse(&cfg); err != nil {
		log.Fatal("failed to parse .env to config")
	}

	fmt.Println(cfg)
}
