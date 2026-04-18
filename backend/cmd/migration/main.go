package main

import (
	"flag"
	"fmt"
	"log"
	"skilllvlup/internal/config"
	"strings"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

type migrationLogger struct{}

func (l *migrationLogger) Printf(format string, v ...any) {
	msg := fmt.Sprintf(format, v...)
	if !strings.Contains(msg, "no change") {
		fmt.Printf("[MIGRATE] %s", msg)
	}
}

func (l *migrationLogger) Verbose() bool {
	return true
}

func main() {
	var (
		configPath string
		direction  string
		force      int
	)

	flag.StringVar(&configPath, "config", "config/config.yaml", "path to config file")
	flag.StringVar(&direction, "direction", "up", "migration direction: up, down, or reset")
	flag.IntVar(&force, "force", -1, "force specific migration version")
	flag.Parse()

	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		log.Fatalf("Error loading config: %s", err)
	}

	m, err := migrate.New("file://migrations/sql", cfg.Postgres.URL)
	if err != nil {
		log.Fatalf("Could not create migrate instance: %v", err)
	}

	m.Log = &migrationLogger{}

	if force != -1 {
		if err := m.Force(force); err != nil {
			log.Fatalf("Force failed: %v", err)
		}
		fmt.Printf("Forced version to %d\n", force)
		return
	}

	switch direction {
	case "up":
		err = m.Up()
	case "down":
		err = m.Down()
	case "reset":
		fmt.Println("RESET: Attempting to drop all tables...")
		// Игнорируем ошибку при Drop, если таблицы миграций еще нет
		_ = m.Drop()

		// Пересоздаем инстанс, так как Drop закрывает соединение
		m, err = migrate.New("file://migrations/sql", cfg.Postgres.URL)
		if err != nil {
			log.Fatalf("Could not recreate migrate instance: %v", err)
		}
		m.Log = &migrationLogger{}
		fmt.Println("RESET: Applying migrations from scratch...")
		err = m.Up()
	}

	if err != nil && err != migrate.ErrNoChange {
		log.Fatalf("Migration failed: %v", err)
	} else if err == migrate.ErrNoChange {
		fmt.Println("Database is already up to date.")
	} else {
		fmt.Printf("Migration %s finished successfully.\n", direction)
	}
}
