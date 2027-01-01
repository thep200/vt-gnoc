// Package config reads the settings of this service from the environment.
package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

type Config struct {
	HTTPPort        string
	DatabaseURL     string
	AuthGRPCAddr    string
	InternalSecret  string
	KafkaBrokers    []string
	OrgPullInterval time.Duration
	// AutoCloseAfter closes a resolved request its requester never confirmed.
	AutoCloseAfter time.Duration
	// WebURL is the address people open; notifications link to it when set.
	WebURL string
	SMTP   SMTP
}

// SMTP is optional: without Addr notifications are only logged.
type SMTP struct {
	Addr     string
	From     string
	Username string
	Password string
}

func Load() (*Config, error) {
	c := &Config{
		HTTPPort:       env("SR_HTTP_PORT", "4101"),
		DatabaseURL:    os.Getenv("SR_DATABASE_URL"),
		AuthGRPCAddr:   os.Getenv("SR_AUTH_GRPC_ADDR"),
		InternalSecret: os.Getenv("INTERNAL_SECRET"),
		WebURL:         strings.TrimRight(os.Getenv("SR_WEB_URL"), "/"),
		SMTP: SMTP{
			Addr: os.Getenv("SR_SMTP_ADDR"), From: os.Getenv("SR_SMTP_FROM"),
			Username: os.Getenv("SR_SMTP_USERNAME"), Password: os.Getenv("SR_SMTP_PASSWORD"),
		},
	}
	for _, b := range strings.Split(os.Getenv("SR_KAFKA_BROKERS"), ",") {
		if b = strings.TrimSpace(b); b != "" {
			c.KafkaBrokers = append(c.KafkaBrokers, b)
		}
	}

	var errs []error
	for name, v := range map[string]string{
		"SR_DATABASE_URL": c.DatabaseURL, "SR_AUTH_GRPC_ADDR": c.AuthGRPCAddr, "INTERNAL_SECRET": c.InternalSecret,
	} {
		if v == "" {
			errs = append(errs, fmt.Errorf("%s is required", name))
		}
	}
	if c.SMTP.Addr != "" && c.SMTP.From == "" {
		errs = append(errs, errors.New("SR_SMTP_FROM is required with SR_SMTP_ADDR"))
	}
	var err error
	if c.OrgPullInterval, err = duration("SR_ORG_PULL_INTERVAL", time.Minute); err != nil {
		errs = append(errs, err)
	}
	if c.AutoCloseAfter, err = duration("SR_AUTO_CLOSE_AFTER", 72*time.Hour); err != nil {
		errs = append(errs, err)
	}
	return c, errors.Join(errs...)
}

func env(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}

func duration(name string, fallback time.Duration) (time.Duration, error) {
	v := os.Getenv(name)
	if v == "" {
		return fallback, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil || d <= 0 {
		return 0, fmt.Errorf("%s must be a positive duration such as 30s", name)
	}
	return d, nil
}
