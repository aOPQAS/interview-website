package main

import (
	"os"
	"strconv"

	"github.com/BackendTigr/Backend2/config"
	"github.com/BackendTigr/Backend2/internal/deps"
	"github.com/BackendTigr/Backend2/internal/pgsql"
	"github.com/BackendTigr/Backend2/internal/server"
	"github.com/BackendTigr/Backend2/internal/tgnotifier"
	chat "github.com/BackendTigr/Backend2/internal/ws_chat"
	"github.com/BackendTigr/Backend2/pkg/log"
	"github.com/caarlos0/env/v8"
	"github.com/joho/godotenv"
	"go.uber.org/zap"

	_ "github.com/BackendTigr/Backend2/docs"
)

// https://docs.gofiber.io/contrib/swagger/

// @title Fiber Example API
// @version 1.0
// @description This is a sample swagger for Fiber
// @termsOfService http://swagger.io/terms/
// @contact.name API Support
// @contact.email fiber@swagger.io
// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html
// @host localhost:8080
// @BasePath /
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

	// string conversion. Atoi - ascii to integer
	myID, err := strconv.Atoi(cfg.Telegram.MyID)
	if err != nil {
		log.Fatal("failed to convert my ID", zap.Error(err))
	}

	notifier, err := tgnotifier.New(cfg.Telegram.BotToken, int64(myID))
	if err != nil {
		log.Info("failed to create Bot Instance", zap.Error(err))
	}

	s := server.New(&deps.Deps{
		PG: pg,
		TG: notifier,
	})

	chat.SetupRoutes(s.App)

	if err := s.App.Listen(":" + cfg.Server.Port); err != nil {
		log.Fatal("failed to start server", zap.Error(err))
	}

	if err := s.App.Listen(":" + cfg.Server.Port); err != nil {
		log.Fatal("failed to start server", zap.Error(err))
	}

}
