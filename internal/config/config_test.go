package config

import (
	"encoding/base64"
	"testing"
)

func productionConfig() Config {
	return Config{
		Environment:           "production",
		AppBaseURL:            "https://desk.example.com",
		GinMode:               "release",
		AppUser:               "admin",
		AppPassword:           "mossy-forest-amber-river-2048",
		SMTPHost:              "smtp.example.com",
		SMTPPort:              587,
		SMTPUser:              "service@example.com",
		SMTPPassword:          "smtp-test-secret",
		SMTPFrom:              "service@example.com",
		SessionCookieSecure:   true,
		TrustedProxies:        "10.250.250.2",
		MFAEncryptionKey:      base64.StdEncoding.EncodeToString(make([]byte, 32)),
		OffsiteBackupRequired: true,
		BackupDir:             "/backups",
		DatabaseURL:           "postgres://ticket-app:secret@postgres/ticketdb",
	}
}

func TestValidateAcceptsProductionSettings(t *testing.T) {
	if err := productionConfig().Validate(); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
}

func TestValidateRejectsUnsafeProductionSettings(t *testing.T) {
	tests := []struct {
		name   string
		update func(*Config)
	}{
		{name: "weak bootstrap password", update: func(cfg *Config) { cfg.AppPassword = "admin" }},
		{name: "short bootstrap password", update: func(cfg *Config) { cfg.AppPassword = "short" }},
		{name: "insecure session cookie", update: func(cfg *Config) { cfg.SessionCookieSecure = false }},
		{name: "missing trusted proxy", update: func(cfg *Config) { cfg.TrustedProxies = "" }},
		{name: "missing offsite backup", update: func(cfg *Config) { cfg.OffsiteBackupRequired = false }},
		{name: "missing backup directory", update: func(cfg *Config) { cfg.BackupDir = "" }},
		{name: "debug gin mode", update: func(cfg *Config) { cfg.GinMode = "debug" }},
		{name: "non-postgres database", update: func(cfg *Config) { cfg.DatabaseURL = "" }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			cfg := productionConfig()
			test.update(&cfg)
			if err := cfg.Validate(); err == nil {
				t.Fatal("Validate() accepted an unsafe production configuration")
			}
		})
	}
}

func TestValidateLeavesDevelopmentDefaultsAvailable(t *testing.T) {
	cfg := Config{Environment: "development", AppUser: "admin", AppPassword: "admin"}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("development config should remain usable: %v", err)
	}
}
