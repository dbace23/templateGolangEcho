package database

import (
	"fmt"
	"log/slog"
	"os"
	"strings"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func InitDB() *gorm.DB {
	host := strings.TrimSpace(os.Getenv("DB_HOST"))
	port := strings.TrimSpace(os.Getenv("DB_PORT"))
	user := strings.TrimSpace(os.Getenv("DB_USER"))
	pass := strings.TrimSpace(os.Getenv("DB_PASSWORD"))
	name := strings.TrimSpace(os.Getenv("DB_NAME"))
	sslmode := strings.TrimSpace(os.Getenv("DB_SSLMODE"))

	if sslmode == "" {
		sslmode = "require"
	}

	// Log (safe) connection info
	slog.Info("db env", "host", host, "port", port, "user", user, "db", name, "sslmode", sslmode)

	// Build DSN
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=Asia/Jakarta",
		host, user, pass, name, port, sslmode,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		slog.Error("failed to initialize database", "error", err)
		panic(err)
	}

	sqlDB, err := db.DB()
	if err == nil {
		if err := sqlDB.Ping(); err != nil {
			slog.Error("database ping failed", "error", err)
			panic(err)
		}
	}

	slog.Info("Database connected successfully")
	return db
}
