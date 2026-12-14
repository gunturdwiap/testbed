package config

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	DB struct {
		DSN         string
		MaxOpen     int
		MaxIdle     int
		MaxIdleTime time.Duration
	}
	SMTP struct {
		Host     string
		Port     int
		Username string
		Password string
		Sender   string
	}
	Log struct {
		Level  slog.Level
		Format string // "text" or "json"
	}
	JobPollInterval time.Duration
}

func Load() (Config, error) {
	var cfg Config
	var errs []error

	// DB
	dbName := envStr("DB_DATABASE", "")
	dbUser := envStr("DB_USERNAME", "")
	dbPass := envStr("DB_PASSWORD", "")
	dbHost := envStr("DB_HOST", "localhost")
	dbPort := envStr("DB_PORT", "5432")
	dbSSLMode := envStr("DB_SSLMODE", "disable")

	cfg.DB.DSN = buildPostgresDSN(dbUser, dbPass, dbHost, dbPort, dbName, dbSSLMode)
	maxOpen, err := envInt("DB_MAX_OPEN", 20)
	if err != nil {
		errs = append(errs, err)
	}
	cfg.DB.MaxOpen = maxOpen
	maxIdle, err := envInt("DB_MAX_IDLE", 20)
	if err != nil {
		errs = append(errs, err)
	}
	cfg.DB.MaxIdle = maxIdle
	maxIdleTime, err := envDuration("DB_MAX_IDLE_TIME", 15*time.Minute)
	if err != nil {
		errs = append(errs, err)
	}
	cfg.DB.MaxIdleTime = maxIdleTime

	// SMTP
	cfg.SMTP.Host = envStr("SMTP_HOST", "localhost")

	port, err := envInt("SMTP_PORT", 587)
	if err != nil {
		errs = append(errs, err)
	}
	cfg.SMTP.Port = port

	cfg.SMTP.Username = envStr("SMTP_USERNAME", "")
	cfg.SMTP.Password = envStr("SMTP_PASSWORD", "")
	cfg.SMTP.Sender = envStr("SMTP_SENDER", "")

	// Log
	level, err := envLogLevel("LOG_LEVEL", slog.LevelInfo)
	if err != nil {
		errs = append(errs, err)
	}
	cfg.Log.Level = level

	cfg.Log.Format = strings.ToLower(envStr("LOG_FORMAT", "json"))

	// Worker
	interval, err := envDuration("JOB_POLL_INTERVAL", 5*time.Second)
	if err != nil {
		errs = append(errs, err)
	}
	cfg.JobPollInterval = interval

	if err := cfg.Validate(); err != nil {
		errs = append(errs, err)
	}

	return cfg, errors.Join(errs...)
}

func (c Config) Validate() error {
	var errs []error

	if c.DB.DSN == "" {
		errs = append(errs, errors.New("DB_DSN is required"))
	}
	if c.DB.MaxOpen < 0 {
		errs = append(errs, errors.New("DB_MAX_OPEN is required"))
	}
	if c.DB.MaxIdle < 0 {
		errs = append(errs, errors.New("DB_MAX_IDLE is required"))
	}
	if c.DB.MaxIdleTime < 0 {
		errs = append(errs, errors.New("DB_MAX_IDLE is required"))
	}
	if c.DB.DSN == "" {
		errs = append(errs, errors.New("DB_DSN is required"))
	}
	if c.SMTP.Host == "" {
		errs = append(errs, errors.New("SMTP_HOST is required"))
	}
	if c.SMTP.Port <= 0 || c.SMTP.Port > 65535 {
		errs = append(errs, fmt.Errorf("SMTP_PORT must be 1..65535, got %d", c.SMTP.Port))
	}
	if c.SMTP.Sender == "" {
		errs = append(errs, errors.New("SMTP_SENDER is required"))
	}
	if c.Log.Format != "text" && c.Log.Format != "json" {
		errs = append(errs, fmt.Errorf("LOG_FORMAT must be \"text\" or \"json\", got %q", c.Log.Format))
	}
	if c.JobPollInterval <= 0 {
		errs = append(errs, fmt.Errorf("JOB_POLL_INTERVAL must be > 0, got %s", c.JobPollInterval))
	}

	return errors.Join(errs...)
}

func envStr(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func envInt(key string, def int) (int, error) {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("%s: invalid int %q: %w", key, v, err)
	}
	return n, nil
}

func envDuration(key string, def time.Duration) (time.Duration, error) {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return 0, fmt.Errorf("%s: invalid duration %q: %w", key, v, err)
	}
	return d, nil
}

func envLogLevel(key string, def slog.Level) (slog.Level, error) {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def, nil
	}
	var lvl slog.Level
	if err := lvl.UnmarshalText([]byte(v)); err != nil {
		return 0, fmt.Errorf("%s: invalid log level %q: %w", key, v, err)
	}
	return lvl, nil
}

func buildPostgresDSN(user, password, host, port, dbName, sslMode string) string {
	if dbName == "" && user == "" && password == "" {
		return ""
	}

	netHostPort := func(host, port string) string {
		if port == "" {
			return host
		}
		return net.JoinHostPort(host, port)
	}

	u := &url.URL{
		Scheme: "postgres",
		Host:   netHostPort(host, port),
		Path:   dbName,
	}

	if user != "" || password != "" {
		if password != "" {
			u.User = url.UserPassword(user, password)
		} else {
			u.User = url.User(user)
		}
	}

	if sslMode != "" {
		q := u.Query()
		q.Set("sslmode", sslMode)
		u.RawQuery = q.Encode()
	}

	return u.String()
}
