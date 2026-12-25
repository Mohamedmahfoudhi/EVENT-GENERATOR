// Package config loads the application configuration from environment variables.
package config

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/caarlos0/env/v11"
)

const EnvProduction = "production"

type Config struct {
	Env      string `env:"APP_ENV" envDefault:"development"`
	LogLevel string `env:"LOG_LEVEL" envDefault:"info"`
	// AppURL is the public origin of the web application. It is used in emails and for CSRF checks.
	AppURL string `env:"APP_URL,required"`
	// AppSecret signs booking links and tickets. Changing it invalidates all of them.
	AppSecret string `env:"APP_SECRET,required"`

	HTTP     HTTP
	Database Database
	Redis    Redis
	Session  Session
	Storage  Storage
	Mail     Mail
}

type HTTP struct {
	Addr string `env:"HTTP_ADDR" envDefault:":8080"`
	// TrustedProxies lists the CIDRs allowed to set X-Forwarded-For. Empty means none.
	TrustedProxies []string `env:"TRUSTED_PROXIES"`
	SwaggerEnabled bool     `env:"SWAGGER_ENABLED" envDefault:"false"`
	// MetricsAddr serves numbers for Prometheus and a health check. It must not be reachable from outside. Empty means off.
	MetricsAddr string `env:"METRICS_ADDR"`
}

type Database struct {
	URL          string `env:"DATABASE_URL,required"`
	MaxOpenConns int    `env:"DATABASE_MAX_OPEN_CONNS" envDefault:"20"`
	MaxIdleConns int    `env:"DATABASE_MAX_IDLE_CONNS" envDefault:"5"`
}

type Redis struct {
	URL string `env:"REDIS_URL,required"`
}

type Session struct {
	IdleTTL     time.Duration `env:"SESSION_IDLE_TTL" envDefault:"168h"`
	AbsoluteTTL time.Duration `env:"SESSION_ABSOLUTE_TTL" envDefault:"720h"`
}

type Storage struct {
	Endpoint  string `env:"S3_ENDPOINT,required"`
	Region    string `env:"S3_REGION" envDefault:"us-east-1"`
	Bucket    string `env:"S3_BUCKET,required"`
	AccessKey string `env:"S3_ACCESS_KEY,required"`
	SecretKey string `env:"S3_SECRET_KEY,required"`
	UseTLS    bool   `env:"S3_USE_TLS" envDefault:"true"`
}

type Mail struct {
	Host     string `env:"SMTP_HOST,required"`
	Port     int    `env:"SMTP_PORT" envDefault:"587"`
	Username string `env:"SMTP_USERNAME"`
	Password string `env:"SMTP_PASSWORD"`
	// TLS is "mandatory" or "none". "none" is refused in production.
	TLS  string `env:"SMTP_TLS" envDefault:"mandatory"`
	From string `env:"MAIL_FROM,required"`
}

func Load() (Config, error) {
	cfg, err := env.ParseAs[Config]()
	if err != nil {
		return Config{}, fmt.Errorf("load configuration: %w", err)
	}
	cfg.AppURL = strings.TrimRight(cfg.AppURL, "/")
	if err := cfg.validate(); err != nil {
		return Config{}, fmt.Errorf("invalid configuration: %w", err)
	}
	return cfg, nil
}

func (c Config) IsProduction() bool { return c.Env == EnvProduction }

// SecureCookies reports whether the web application is served over HTTPS.
func (c Config) SecureCookies() bool { return strings.HasPrefix(c.AppURL, "https://") }

func (c Config) validate() error {
	var errs []error
	u, err := url.Parse(c.AppURL)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") || u.Path != "" {
		errs = append(errs, errors.New("APP_URL must be an origin such as https://instantevent.tn"))
	}
	if len(c.AppSecret) < 32 {
		errs = append(errs, errors.New("APP_SECRET must have at least 32 characters"))
	}
	if c.Mail.TLS != "mandatory" && c.Mail.TLS != "none" {
		errs = append(errs, errors.New(`SMTP_TLS must be "mandatory" or "none"`))
	}
	if c.Session.IdleTTL <= 0 || c.Session.AbsoluteTTL < c.Session.IdleTTL {
		errs = append(errs, errors.New("SESSION_ABSOLUTE_TTL must be at least SESSION_IDLE_TTL"))
	}
	if c.IsProduction() {
		if !c.SecureCookies() {
			errs = append(errs, errors.New("APP_URL must use https in production"))
		}
		if c.Mail.TLS == "none" {
			errs = append(errs, errors.New("SMTP_TLS cannot be none in production"))
		}
	}
	return errors.Join(errs...)
}
