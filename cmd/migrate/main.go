package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/pressly/goose/v3"

	"github.com/estenity95/go-course-4/internal/config"
	"github.com/estenity95/go-course-4/internal/db"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatalf("usage: go run ./cmd/migrate <up|down|status|up-to version>")
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	sqlDB, err := db.NewSQLDB(context.Background(), cfg)
	if err != nil {
		log.Fatalf("connect db: %v", err)
	}
	defer sqlDB.Close()

	if err := goose.SetDialect("postgres"); err != nil {
		log.Fatalf("set dialect: %v", err)
	}

	migrationsDir := "migrations"
	command := os.Args[1]

	switch command {
	case "up":
		if err := goose.Up(sqlDB, migrationsDir); err != nil {
			log.Fatalf("goose up: %v", err)
		}
	case "down":
		if err := goose.Down(sqlDB, migrationsDir); err != nil {
			log.Fatalf("goose down: %v", err)
		}
	case "status":
		if err := goose.Status(sqlDB, migrationsDir); err != nil {
			log.Fatalf("goose status: %v", err)
		}
	case "up-to":
		if len(os.Args) < 3 {
			log.Fatal("usage: go run ./cmd/migrate up-to <version>")
		}
		version, err := strconv.ParseInt(os.Args[2], 10, 64)
		if err != nil {
			log.Fatalf("invalid version: %v", err)
		}
		if err := goose.UpTo(sqlDB, migrationsDir, version); err != nil {
			log.Fatalf("goose up-to: %v", err)
		}
	default:
		log.Fatal(errors.New("unknown command: " + command))
	}

	fmt.Println("migration command completed successfully")
}
