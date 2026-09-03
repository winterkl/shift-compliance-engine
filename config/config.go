package config

import (
	"fmt"

	"github.com/ilyakaznacheev/cleanenv"
)

type (
	Config struct {
		App    App    `yaml:"app"`
		Http   HTTP   `yaml:"http"`
		Pg     PG     `yaml:"postgres"`
		Oauth  OAUTH  `yaml:"oauth"`
		Smtp   Smtp   `yaml:"smtp"`
		Client Client `yaml:"client"`
		Tracer Tracer `yaml:"tracer"`
	}

	App struct {
		Env     string `yaml:"env" env-required:"true"`
		Service string `yaml:"service" env-required:"true"`
	}

	HTTP struct {
		Port string `env-required:"true" yaml:"port"`
		Host string `env-required:"true" yaml:"host"`
	}

	PG struct {
		Host     string `env-required:"true" yaml:"host"`
		Port     string `env-required:"true" yaml:"port"`
		User     string `env-required:"true" yaml:"user"`
		Password string `env-required:"true" yaml:"password" env:"PG_PASSWORD"`
		DbName   string `env-required:"true" yaml:"db_name"`
		SslMode  string `env-required:"true" yaml:"ssl_mode"`
	}

	OAUTH struct {
		Host     string   `env-required:"true" yaml:"host"`
		ClientID string   `env-required:"true" yaml:"client_id"`
		Secret   string   `env-required:"true" yaml:"secret" env:"OAUTH_SECRET"`
		Scopes   []string `env-required:"true" yaml:"scopes"`
	}

	Smtp struct {
		Host     string `env-required:"true" yaml:"host"`
		Port     int    `env-required:"true" yaml:"port"`
		User     string `env-required:"true" yaml:"user"`
		Password string `env-required:"true" yaml:"password" env:"SMTP_PASSWORD"`
	}

	Client struct {
		Domain string `yaml:"domain"`
	}

	Tracer struct {
		Host          string `yaml:"host" env-required:"true"`
		Service       string `yaml:"service" env-required:"true"`
		DeploymentKey string `yaml:"deployment_key" env-required:"true"`
		IsEnabled     bool   `yaml:"is_enabled"`
	}
)

func NewConfig() (*Config, error) {
	cfg := &Config{}
	if err := cleanenv.ReadConfig("./config/config.yaml", cfg); err != nil {
		return nil, fmt.Errorf("config error: %w", err)
	}
	return cfg, nil
}

func (db *PG) GetDSN() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s", db.User, db.Password, db.Host, db.Port, db.DbName, db.SslMode)
}
