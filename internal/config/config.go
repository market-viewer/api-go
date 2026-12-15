package config

import (
	"net"
	"net/url"
	"time"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	Address           string `envconfig:"ADDRESS" default:":8080"`
	DeployEnvironment string `envconfig:"DEPLOY_ENVIRONMENT" default:"local"`
	FrontendURL       string `envconfig:"FRONTEND_URL" default:"http://localhost:3000"`
	ShowErrorTrace    bool   `envconfig:"SHOW_ERROR_TRACE" default:"false"`

	DB      DBConfig
	JWT     JWTConfig
	Encrypt EncryptConfig
	GitHub  GitHubConfig
	Gemini  GeminiConfig
}

type DBConfig struct {
	Host     string `envconfig:"POSTGRES_HOST" default:"localhost"`
	Port     string `envconfig:"POSTGRES_PORT" default:"5432"`
	Name     string `envconfig:"POSTGRES_DB" required:"true"`
	User     string `envconfig:"POSTGRES_USER" required:"true"`
	Password string `envconfig:"POSTGRES_PASSWORD" required:"true"`
}

func (dc DBConfig) ConnString() string {
	u := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(dc.User, dc.Password),
		Host:   net.JoinHostPort(dc.Host, dc.Port),
		Path:   dc.Name,
	}

	return u.String()
}

type JWTConfig struct {
	Secret            string        `envconfig:"JWT_SECRET" required:"true"`
	Expiration        time.Duration `envconfig:"JWT_EXPIRATION" default:"10m"`
	RefreshExpiration time.Duration `envconfig:"JWT_REFRESH_EXPIRATION" default:"120h"`
}

type EncryptConfig struct {
	Password string `envconfig:"ENCRYPT_PASSWORD" required:"true"`
	Salt     string `envconfig:"ENCRYPT_SALT" required:"true"`
}

// GitHub SSO is optional, as in the Spring app.
type GitHubConfig struct {
	ClientID     string `envconfig:"GITHUB_CLIENT_ID"`
	ClientSecret string `envconfig:"GITHUB_CLIENT_SECRET"`
}

type GeminiConfig struct {
	Model string `envconfig:"GEMINI_MODEL" default:"gemini-2.5-flash"`
}

func Load() (Config, error) {
	var cfg Config
	err := envconfig.Process("", &cfg)
	return cfg, err
}
