package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"strings"

	"gorm.io/gorm"

	"shortlink/internal/config"
	"shortlink/internal/database"
	"shortlink/internal/domain"
	"shortlink/internal/httpapi"
	"shortlink/internal/security"
)

func main() {
	email := flag.String("email", "", "admin email")
	displayName := flag.String("name", "Administrator", "admin display name")
	password := flag.String("password", "", "admin password")
	flag.Parse()
	if *email == "" || *password == "" {
		fmt.Fprintln(os.Stderr, "-email and -password are required")
		os.Exit(2)
	}

	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	cfg, err := config.Load()
	if err != nil {
		logger.Error("load config", "error", err)
		os.Exit(1)
	}
	db, err := database.Open(cfg, logger)
	if err != nil {
		logger.Error("open database", "error", err)
		os.Exit(1)
	}
	if err := httpapi.Migrate(db); err != nil {
		logger.Error("migrate database", "error", err)
		os.Exit(1)
	}

	hash, err := security.HashPassword(*password)
	if err != nil {
		logger.Error("hash password", "error", err)
		os.Exit(1)
	}
	normalizedEmail := strings.ToLower(strings.TrimSpace(*email))
	var user domain.User
	err = db.WithContext(context.Background()).Where("email = ?", normalizedEmail).First(&user).Error
	switch {
	case err == nil:
		if err := db.Model(&user).Updates(map[string]any{
			"display_name":  strings.TrimSpace(*displayName),
			"password_hash": hash,
			"role":          domain.RoleAdmin,
		}).Error; err != nil {
			logger.Error("update admin", "error", err)
			os.Exit(1)
		}
	case errors.Is(err, gorm.ErrRecordNotFound):
		user = domain.User{
			Email:        normalizedEmail,
			DisplayName:  strings.TrimSpace(*displayName),
			PasswordHash: hash,
			Role:         domain.RoleAdmin,
		}
		if err := db.Create(&user).Error; err != nil {
			logger.Error("create admin", "error", err)
			os.Exit(1)
		}
	default:
		logger.Error("find admin", "error", err)
		os.Exit(1)
	}
	fmt.Printf("admin ready: %s\n", normalizedEmail)
}
