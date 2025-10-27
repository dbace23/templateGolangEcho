package main

import (
	"log"
	"log/slog"
	"os"

	"library/app/httpServer/common"
	"library/config"
	"library/model"
	"library/util/database"

	"github.com/joho/godotenv"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{AddSource: true}))
	slog.SetDefault(logger)

	if err := godotenv.Load(); err != nil {
		slog.Warn("no .env file found, using system environment")
	}

	cfg := config.Load()
	db := database.InitDB()
	slog.Info("Database ready", "db", db)

	if err := db.AutoMigrate(
		&model.User{},
		&model.Author{},
		&model.Genre{},
		&model.Book{},
		&model.Loan{},
	); err != nil {
		log.Fatal("automigrate failed: ", err)
	}

	slog.Info("AutoMigrate completed successfully")

	e := common.New(common.Deps{DB: db, JWTSecret: cfg.JWTSecret, JWTTTL: cfg.JWTTTL})

	logger.Info("server starting", "port", cfg.Port)
	if err := e.Start(":" + cfg.Port); err != nil {
		logger.Error("server stopped", "error", err)
	}
}
