package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port                   string
	DatabaseURL            string
	SupabaseURL            string
	SupabasePublishableKey string
}

func Load() (Config, error) {

	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		return Config{}, fmt.Errorf("load .env: %w", err)
	}

	port := os.Getenv("PORT")

	if port == "" {
		port = "8080"
	}

	databaseURL := os.Getenv("DATABASE_URL")
	supabaseURL := strings.TrimRight(
		os.Getenv("SUPABASE_URL"),
		"/",
	)
	publishableKey := os.Getenv("SUPABASE_PUBLISHABLE_KEY")

	if databaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}

	if supabaseURL == "" {
		return Config{}, fmt.Errorf("SUPABASE_URL is required")
	}

	if publishableKey == "" {
		return Config{}, fmt.Errorf(
			"SUPABASE_PUBLISHABLE_KEY is required",
		)
	}

	return Config{
		Port:                   port,
		DatabaseURL:            databaseURL,
		SupabaseURL:            supabaseURL,
		SupabasePublishableKey: publishableKey,
	}, nil
}
