package config

import (
	"context"
	"fmt"
	"os"

	"github.com/caarlos0/env/v11"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Config struct {
	DatabaseHost  string `env:"DATABASE_HOST" envDefault:"localhost"`
	DatabasePort  uint16 `env:"DATABASE_PORT" envDefault:"5432"`
	DatabaseName  string `env:"DATABASE_NAME" envDefault:"cloud_castle"`
	DatabaseUser  string `env:"DATABASE_USER" envDefault:"cloud_castle"`
	DatabasePass  string `env:"DATABASE_PASS" envDefault:"topsecret"`
	PostmarkToken string `env:"POSTMARK_TOKEN" envDefault:"missingToken"`
	JWTSecret     string `env:"JWT_SECRET"`
}

func (c *Config) ConnectionString() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		c.DatabaseHost, c.DatabasePort, c.DatabaseUser, c.DatabasePass, c.DatabaseName)
}

func (c *Config) BuildDatabaseURL() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%d/%s",
		c.DatabaseUser, c.DatabasePass, c.DatabaseHost, c.DatabasePort, c.DatabaseName)
}

func MustReadConfig() Config {
	var config Config
	env.Must(config, env.Parse(&config))
	return config
}

func MustGetConnectionPool() *pgxpool.Pool {
	cfg := MustReadConfig()
	url := cfg.BuildDatabaseURL()
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		fmt.Fprintf(os.Stderr, "create database connection pool '%s': %v\n", url, err)
		os.Exit(1)
	}
	return pool
}

func MustGetConnection() *pgx.Conn {
	cfg := MustReadConfig()
	url := cfg.BuildDatabaseURL()
	conn, err := pgx.Connect(context.Background(), url)
	if err != nil {
		fmt.Fprintf(os.Stderr, "create database connection '%s': %v\n", url, err)
		os.Exit(1)
	}
	return conn
}
