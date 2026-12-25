package config

import (
	"encoding/base64"
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Port                  string
	AppBaseURL            string
	DatabaseURL           string
	SQLitePath            string
	ExcelPath             string
	ExcelSheet            string
	IncludeInactive       bool
	Timezone              string
	Environment           string
	GinMode               string
	TrustedProxies        string
	AppUser               string
	AppPassword           string
	SMTPHost              string
	SMTPPort              int
	SMTPUser              string
	SMTPPassword          string
	SMTPFrom              string
	SMTPFromName          string
	MailIMAPHost          string
	MailIMAPPort          int
	MailIMAPUsername      string
	MailIMAPPassword      string
	MailIMAPFolder        string
	MailPollInterval      time.Duration
	GroqAPIKey            string
	GroqModel             string
	AttachmentDir         string
	BackupDir             string
	BackupInterval        time.Duration
	OffsiteBackupRequired bool
	SessionCookieSecure   bool
	MFAEncryptionKey      string
	EmailWebhookSecret    string
	SLABusinessHours      bool
	SLABusinessStart      string
	SLABusinessEnd        string
	SLABusinessDays       string
	SLAHolidays           string
}

func Load() (Config, error) {
	_ = godotenv.Load()
	smtpPort, err := strconv.Atoi(value("SMTP_PORT", "587"))
	if err != nil {
		return Config{}, err
	}
	mailIMAPPort, err := strconv.Atoi(value("MAIL_IMAP_PORT", "993"))
	if err != nil {
		return Config{}, fmt.Errorf("MAIL_IMAP_PORT must be an integer")
	}
	mailPollInterval, err := time.ParseDuration(value("MAIL_POLL_INTERVAL", "1m"))
	if err != nil {
		return Config{}, fmt.Errorf("MAIL_POLL_INTERVAL must be a Go duration such as 1m")
	}
	backupIntervalSeconds, err := strconv.Atoi(value("BACKUP_INTERVAL_SECONDS", "86400"))
	if err != nil || backupIntervalSeconds < 60 {
		return Config{}, fmt.Errorf("BACKUP_INTERVAL_SECONDS must be an integer of at least 60")
	}
	appBaseURL := value("APP_BASE_URL", "http://localhost:18080")
	secureCookieDefault := strings.EqualFold(value("APP_ENV", "development"), "production")
	if parsed, parseErr := url.Parse(appBaseURL); parseErr == nil && strings.EqualFold(parsed.Scheme, "https") {
		secureCookieDefault = true
	}
	cfg := Config{
		Port:                  value("PORT", "8080"),
		AppBaseURL:            appBaseURL,
		DatabaseURL:           value("DATABASE_URL", ""),
		SQLitePath:            value("SQLITE_PATH", "tickets.db"),
		ExcelPath:             value("EXCEL_PATH", "employees.xlsx"),
		ExcelSheet:            value("EXCEL_SHEET", "Master File"),
		IncludeInactive:       strings.EqualFold(value("INCLUDE_INACTIVE", "true"), "true"),
		Timezone:              value("APP_TIMEZONE", "Asia/Dhaka"),
		Environment:           strings.ToLower(value("APP_ENV", "development")),
		GinMode:               value("GIN_MODE", ""),
		TrustedProxies:        value("TRUSTED_PROXIES", ""),
		AppUser:               value("APP_USER", ""),
		AppPassword:           value("APP_PASS", ""),
		SMTPHost:              value("SMTP_HOST", ""),
		SMTPPort:              smtpPort,
		SMTPUser:              value("SMTP_USER", ""),
		SMTPPassword:          value("SMTP_PASS", ""),
		SMTPFrom:              value("SMTP_FROM", value("SMTP_USER", "")),
		SMTPFromName:          value("SMTP_FROM_NAME", "Auto Ticket System"),
		MailIMAPHost:          value("MAIL_IMAP_HOST", ""),
		MailIMAPPort:          mailIMAPPort,
		MailIMAPUsername:      value("MAIL_IMAP_USER", ""),
		MailIMAPPassword:      value("MAIL_IMAP_PASSWORD", ""),
		MailIMAPFolder:        value("MAIL_IMAP_FOLDER", "INBOX"),
		MailPollInterval:      mailPollInterval,
		GroqAPIKey:            value("GROQ_API_KEY", ""),
		GroqModel:             value("GROQ_MODEL", "openai/gpt-oss-20b"),
		AttachmentDir:         value("ATTACHMENT_DIR", "attachments"),
		BackupDir:             value("BACKUP_DIR", ""),
		BackupInterval:        time.Duration(backupIntervalSeconds) * time.Second,
		OffsiteBackupRequired: strings.EqualFold(value("OFFSITE_BACKUP_REQUIRED", "false"), "true"),
		SessionCookieSecure:   strings.EqualFold(value("SESSION_COOKIE_SECURE", strconv.FormatBool(secureCookieDefault)), "true"),
		MFAEncryptionKey:      value("MFA_ENCRYPTION_KEY", ""),
		EmailWebhookSecret:    value("EMAIL_WEBHOOK_SECRET", ""),
		SLABusinessHours:      strings.EqualFold(value("SLA_BUSINESS_HOURS", "false"), "true"),
		SLABusinessStart:      value("SLA_BUSINESS_START", "09:00"),
		SLABusinessEnd:        value("SLA_BUSINESS_END", "17:00"),
		SLABusinessDays:       value("SLA_BUSINESS_DAYS", "Mon,Tue,Wed,Thu,Fri"),
		SLAHolidays:           value("SLA_HOLIDAYS", ""),
	}
	mailFieldsSet := cfg.MailIMAPHost != "" || cfg.MailIMAPUsername != "" || cfg.MailIMAPPassword != ""
	if mailFieldsSet && (cfg.MailIMAPHost == "" || cfg.MailIMAPUsername == "" || cfg.MailIMAPPassword == "") {
		return Config{}, fmt.Errorf("MAIL_IMAP_HOST, MAIL_IMAP_USER, and MAIL_IMAP_PASSWORD must all be set to enable email-to-task")
	}
	if cfg.MailIMAPPort < 1 || cfg.MailIMAPPort > 65535 {
		return Config{}, fmt.Errorf("MAIL_IMAP_PORT must be between 1 and 65535")
	}
	if cfg.MailPollInterval < 15*time.Second || cfg.MailPollInterval > 24*time.Hour {
		return Config{}, fmt.Errorf("MAIL_POLL_INTERVAL must be between 15s and 24h")
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// Validate rejects unsafe production settings while leaving local development
// convenient. Production deployments must opt in explicitly with APP_ENV.
func (cfg Config) Validate() error {
	switch cfg.Environment {
	case "development", "test", "production":
	default:
		return fmt.Errorf("APP_ENV must be development, test, or production")
	}
	if cfg.Environment != "production" {
		return nil
	}
	if !strings.EqualFold(cfg.GinMode, "release") {
		return fmt.Errorf("GIN_MODE must be release in production")
	}
	if (cfg.AppUser == "") != (cfg.AppPassword == "") {
		return fmt.Errorf("APP_USER and APP_PASS must either both be set for the first administrator or both be omitted")
	}
	if cfg.AppUser != "" {
		if len([]byte(cfg.AppPassword)) < 16 || strings.EqualFold(cfg.AppPassword, cfg.AppUser) {
			return fmt.Errorf("production bootstrap credentials require a password of at least 16 bytes that differs from the username")
		}
		if strings.EqualFold(cfg.AppPassword, "admin") || strings.EqualFold(cfg.AppPassword, "password") || strings.EqualFold(cfg.AppPassword, "changeme") || strings.EqualFold(cfg.AppPassword, "admin123") || strings.EqualFold(cfg.AppPassword, "password123") {
			return fmt.Errorf("production bootstrap password is a commonly used default")
		}
	}
	if !cfg.SessionCookieSecure {
		return fmt.Errorf("SESSION_COOKIE_SECURE must be true in production")
	}
	if strings.TrimSpace(cfg.TrustedProxies) == "" {
		return fmt.Errorf("TRUSTED_PROXIES must identify the reverse proxy in production")
	}
	if !validTrustedProxies(cfg.TrustedProxies) {
		return fmt.Errorf("TRUSTED_PROXIES must contain valid IP addresses or CIDR ranges")
	}
	if !validMFAEncryptionKey(cfg.MFAEncryptionKey) {
		return fmt.Errorf("MFA_ENCRYPTION_KEY must be a base64 encoded 32-byte key in production")
	}
	publicURL, err := url.Parse(strings.TrimSpace(cfg.AppBaseURL))
	if err != nil || publicURL.Scheme != "https" || publicURL.Hostname() == "" || publicURL.User != nil || publicURL.RawQuery != "" || publicURL.Fragment != "" || (publicURL.Path != "" && publicURL.Path != "/") {
		return fmt.Errorf("APP_BASE_URL must be an HTTPS origin in production")
	}
	if cfg.SMTPHost == "" || cfg.SMTPUser == "" || cfg.SMTPPassword == "" || cfg.SMTPFrom == "" || cfg.SMTPPort < 1 || cfg.SMTPPort > 65535 {
		return fmt.Errorf("SMTP_HOST, SMTP_USER, SMTP_PASS, SMTP_FROM and a valid SMTP_PORT are required in production for password recovery")
	}
	if !cfg.OffsiteBackupRequired || strings.TrimSpace(cfg.BackupDir) == "" {
		return fmt.Errorf("production requires a backup directory and OFFSITE_BACKUP_REQUIRED=true")
	}
	if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(cfg.DatabaseURL)), "postgres://") && !strings.HasPrefix(strings.ToLower(strings.TrimSpace(cfg.DatabaseURL)), "postgresql://") {
		return fmt.Errorf("DATABASE_URL must use PostgreSQL in production")
	}
	return nil
}

func value(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func validTrustedProxies(value string) bool {
	for _, proxy := range strings.Split(value, ",") {
		proxy = strings.TrimSpace(proxy)
		if proxy == "" {
			return false
		}
		if net.ParseIP(proxy) != nil {
			continue
		}
		if _, _, err := net.ParseCIDR(proxy); err != nil {
			return false
		}
	}
	return true
}

func validMFAEncryptionKey(value string) bool {
	value = strings.TrimSpace(value)
	key, err := base64.StdEncoding.DecodeString(value)
	if err != nil {
		key, err = base64.RawStdEncoding.DecodeString(value)
	}
	return err == nil && len(key) == 32
}
