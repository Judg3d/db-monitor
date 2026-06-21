package config

import (
	"bytes"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Config struct {
	RefreshInterval int                 `yaml:"refresh_interval"`
	WebHost         string              `yaml:"web_host"`
	WebPort         int                 `yaml:"web_port"`
	ExternalURL     string              `yaml:"external_url"`
	Notifications   *NotificationConfig `yaml:"notifications"`
	Patroni         *PatroniConfig      `yaml:"patroni"`
	MongoDB         *MongoDBConfig      `yaml:"mongodb"`
	Garage          *GarageConfig       `yaml:"garage"`
	Certificates    []CertificateConfig `yaml:"certificates"`
	Backups         []BackupConfig      `yaml:"backups"`
}

type NotificationConfig struct {
	TokenFile             string `yaml:"token_file"`
	ChatID                any    `yaml:"chat_id"`
	LagAlertBytes         int64  `yaml:"lag_alert_bytes"`
	AlertAfterFailures    int    `yaml:"alert_after_failures"`
	RecoverAfterSuccesses int    `yaml:"recover_after_successes"`
}

type PatroniConfig struct {
	Host          string   `yaml:"host"`
	Hosts         []string `yaml:"hosts"`
	Port          int      `yaml:"port"`
	UseTLS        bool     `yaml:"use_tls"`
	TLSSkipVerify bool     `yaml:"tls_skip_verify"`
	ExpectedNodes int      `yaml:"expected_nodes"`
}

type MongoDBConfig struct {
	Host           string   `yaml:"host"`
	Hosts          []string `yaml:"hosts"`
	Port           int      `yaml:"port"`
	Username       string   `yaml:"username"`
	CredentialFile string   `yaml:"credential_file"`
	ExpectedNodes  int      `yaml:"expected_nodes"`
}

type GarageConfig struct {
	Host           string   `yaml:"host"`
	Hosts          []string `yaml:"hosts"`
	NodeNames      []string `yaml:"node_names"`
	AdminPort      int      `yaml:"admin_port"`
	ExpectedNodes  int      `yaml:"expected_nodes"`
	CredentialFile string   `yaml:"credential_file"`
}

type CertificateConfig struct {
	Name       string   `yaml:"name"`
	Host       string   `yaml:"host"`
	Hosts      []string `yaml:"hosts"`
	Port       int      `yaml:"port"`
	ServerName string   `yaml:"server_name"`
	WarnDays   int      `yaml:"warn_days"`
}

type BackupConfig struct {
	Name        string `yaml:"name"`
	Path        string `yaml:"path"`
	MaxAgeHours int    `yaml:"max_age_hours"`
}

func Load() (Config, string, error) {
	candidates := []string{filepath.Join(".", "config.yml")}
	if exe, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Join(filepath.Dir(exe), "config.yml"))
	}
	for _, candidate := range candidates {
		data, err := os.ReadFile(candidate)
		if err != nil {
			continue
		}
		cfg, err := Parse(data)
		if err != nil {
			return Config{}, "", fmt.Errorf("parse %s: %w", candidate, err)
		}
		return cfg, filepath.Dir(candidate), nil
	}
	return Config{}, "", errors.New("config.yml not found; copy config.example.yml to config.yml and replace placeholders")
}

func Parse(data []byte) (Config, error) {
	var cfg Config
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&cfg); err != nil {
		return Config{}, err
	}
	ApplyDefaults(&cfg)
	if err := Validate(cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func ApplyDefaults(cfg *Config) {
	if cfg.RefreshInterval <= 0 {
		cfg.RefreshInterval = 60
	}
	if cfg.WebPort <= 0 {
		cfg.WebPort = 8080
	}
	if cfg.WebHost == "" {
		cfg.WebHost = "0.0.0.0"
	}
	if cfg.Notifications != nil {
		if cfg.Notifications.AlertAfterFailures <= 0 {
			cfg.Notifications.AlertAfterFailures = 1
		}
		if cfg.Notifications.RecoverAfterSuccesses <= 0 {
			cfg.Notifications.RecoverAfterSuccesses = 1
		}
	}
}

func Validate(cfg Config) error {
	if cfg.RefreshInterval <= 0 {
		return errors.New("refresh_interval must be greater than 0")
	}
	if !validPort(cfg.WebPort) {
		return errors.New("web_port must be in 1..65535")
	}
	if cfg.ExternalURL != "" {
		u, err := url.ParseRequestURI(cfg.ExternalURL)
		if err != nil || u.Scheme == "" || u.Host == "" {
			return errors.New("external_url must be an absolute URL")
		}
	}
	if cfg.Patroni != nil {
		if err := validateHosts("patroni", cfg.Patroni.Host, cfg.Patroni.Hosts); err != nil {
			return err
		}
		if cfg.Patroni.Port != 0 && !validPort(cfg.Patroni.Port) {
			return errors.New("patroni.port must be in 1..65535")
		}
		if cfg.Patroni.ExpectedNodes < 0 {
			return errors.New("patroni.expected_nodes must be non-negative")
		}
	}
	if cfg.MongoDB != nil {
		if err := validateHosts("mongodb", cfg.MongoDB.Host, cfg.MongoDB.Hosts); err != nil {
			return err
		}
		if cfg.MongoDB.Port != 0 && !validPort(cfg.MongoDB.Port) {
			return errors.New("mongodb.port must be in 1..65535")
		}
		if cfg.MongoDB.ExpectedNodes < 0 {
			return errors.New("mongodb.expected_nodes must be non-negative")
		}
		if cfg.MongoDB.Username == "" {
			return errors.New("mongodb.username is required when mongodb is enabled")
		}
		if cfg.MongoDB.CredentialFile == "" {
			return errors.New("mongodb.credential_file is required when mongodb is enabled")
		}
	}
	if cfg.Garage != nil {
		garageHosts := effectiveHosts(cfg.Garage.Host, cfg.Garage.Hosts)
		if len(garageHosts) == 0 {
			return errors.New("garage requires at least one host")
		}
		if cfg.Garage.AdminPort != 0 && !validPort(cfg.Garage.AdminPort) {
			return errors.New("garage.admin_port must be in 1..65535")
		}
		if cfg.Garage.ExpectedNodes < 0 {
			return errors.New("garage.expected_nodes must be non-negative")
		}
		if len(cfg.Garage.NodeNames) != 0 && len(cfg.Garage.NodeNames) != len(garageHosts) {
			return errors.New("garage.node_names length must match hosts length")
		}
	}
	for i, cert := range cfg.Certificates {
		if len(effectiveHosts(cert.Host, cert.Hosts)) == 0 {
			return fmt.Errorf("certificates[%d] requires at least one host", i)
		}
		if cert.Port != 0 && !validPort(cert.Port) {
			return fmt.Errorf("certificates[%d].port must be in 1..65535", i)
		}
		if cert.WarnDays < 0 {
			return fmt.Errorf("certificates[%d].warn_days must be non-negative", i)
		}
	}
	for i, backup := range cfg.Backups {
		if backup.Path == "" {
			return fmt.Errorf("backups[%d].path is required", i)
		}
		if backup.MaxAgeHours <= 0 {
			return fmt.Errorf("backups[%d].max_age_hours must be greater than 0", i)
		}
	}
	return nil
}

func validPort(port int) bool { return port >= 1 && port <= 65535 }

func effectiveHosts(primary string, list []string) []string {
	if len(list) > 0 {
		return list
	}
	if primary != "" {
		return []string{primary}
	}
	return nil
}

func validateHosts(name, primary string, list []string) error {
	if len(effectiveHosts(primary, list)) == 0 {
		return fmt.Errorf("%s requires at least one host", name)
	}
	return nil
}
