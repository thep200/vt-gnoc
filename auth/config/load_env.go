package config

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
)

func LoadEnv(_ context.Context) error {
	if _, err := os.Stat(".env"); os.IsNotExist(err) {
		return errors.New(".env file not found")
	}

	if err := loadEnvFromFile(".env"); err != nil {
		return fmt.Errorf("error loading .env file: %v", err)
	}

	return nil
}

func getMode() string {
	fromEnv := os.Getenv("MODE")
	if fromEnv == "" {
		log.Println("MODE environment variable not set, using default 'local'")
		return "local"
	}
	return fromEnv
}

func trimQuotes(value string) string {
	if len(value) >= 2 {
		if (value[0] == '"' && value[len(value)-1] == '"') ||
			(value[0] == '\'' && value[len(value)-1] == '\'') {
			return value[1 : len(value)-1]
		}
	}
	return value
}

func loadEnvFromFile(filename string) error {
	// Open file
	file, err := os.Open(filename)
	if err != nil {
		return fmt.Errorf("failed to open %s file: %w", filename, err)
	}
	defer file.Close()

	// Read file
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Split key & value
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			return fmt.Errorf("invalid line in %s file: %s", filename, line)
		}

		// Process key and value
		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		// Handle quoted values
		value = trimQuotes(value)

		// Set environment variable
		if err := os.Setenv(key, value); err != nil {
			return fmt.Errorf("failed to set environment variable %s: %w", key, err)
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error reading %s file: %w", filename, err)
	}

	return nil
}
