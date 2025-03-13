package main

import (
	"os"

	"github.com/BackendTigr/Backend2/config"
	"github.com/BackendTigr/Backend2/internal/deps"
	"github.com/BackendTigr/Backend2/internal/pgsql"
	"github.com/BackendTigr/Backend2/internal/server"
	"github.com/BackendTigr/Backend2/pkg/log"
	"github.com/caarlos0/env/v8"
	"github.com/joho/godotenv"
	"go.uber.org/zap"
)

func main() {
	log.Info("setting default timezone to UTC")
	if err := os.Setenv("TZ", "UTC"); err != nil {
		log.Fatal("failed to set UTC timezone", zap.Error(err))
	}

	log.Info("loading .env file")
	if err := godotenv.Load(); err != nil {
		log.Error("failed to load .env file", zap.Error(err))
	}

	log.Info("loading config")
	cfg := config.NewConfig()
	if err := env.Parse(&cfg); err != nil {
		log.Fatal("failed to parse .env to config")
	}

	log.SetLogEncoding(cfg.Logger.Encoding)
	log.SetLogLevel(cfg.Logger.Level)

	log.Info("creating pgsql connection")
	conn, err := pgsql.CreatePostgresConnection(cfg.Postgres)
	if err != nil {
		log.Fatal("failed to make pg connection", zap.Error(err))
	}

	log.Info("loading pgsql client")
	pg := pgsql.NewClient(conn)

	// log.Info("running migrations")
	// if err := pg.RunMigrations(); err != nil {
	// 	log.Fatal("failed to run migrations", zap.Error(err))
	// }

	log.Info("starting server")
	s := server.New(&server.Config{
		ExposeMetrics: false,
	}, &deps.Deps{
		PG: pg,
	})

	if err := s.App.Listen(":" + cfg.Server.Port); err != nil {
		log.Fatal("failed to start server", zap.Error(err))
	}

}
