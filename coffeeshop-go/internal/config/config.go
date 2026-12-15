package config

import (
	"github.com/caarlos0/env/v11"
	"github.com/mastilovic/coffeeshop-go/internal/wallet"
)

type Config struct {
	Port                  int    `env:"PORT" envDefault:"8080"`
	DatabaseURL           string `env:"DATABASE_URL" envDefault:"postgres://coffeeshop:coffeeshop_dev_password@localhost:25432/coffeeshop?sslmode=disable"`
	KeycloakBaseURL       string `env:"KEYCLOAK_BASE_URL" envDefault:"http://localhost:8080"`
	KeycloakRealm         string `env:"KEYCLOAK_REALM" envDefault:"coffeeshop"`
	KeycloakClientID      string `env:"KEYCLOAK_BACKEND_CLIENT_ID" envDefault:"coffeeshop-backend"`
	KeycloakClientSecret  string `env:"KEYCLOAK_BACKEND_CLIENT_SECRET" envDefault:"local-backend-secret"`
	KeycloakJWTIssuerURI  string `env:"KEYCLOAK_JWT_ISSUER_URI" envDefault:"http://localhost:8080/realms/coffeeshop"`
	KeycloakAdminUser     string `env:"KEYCLOAK_ADMIN_USER" envDefault:"admin"`
	KeycloakAdminPassword string `env:"KEYCLOAK_ADMIN_PASSWORD" envDefault:"admin"`
	CORSAllowedOrigins    string `env:"CORS_ALLOWED_ORIGINS" envDefault:"*"`
	SentryDSN             string `env:"SENTRY_DSN" envDefault:""`
	RunMigrations         bool   `env:"RUN_MIGRATIONS" envDefault:"false"`
	MigrationsPath        string `env:"MIGRATIONS_PATH" envDefault:"migrations"`

	// Wallet pass credentials — public enroll stays off until a platform is fully configured.
	ApplePassTypeID         string `env:"APPLE_PASS_TYPE_ID" envDefault:""`
	AppleTeamID             string `env:"APPLE_TEAM_ID" envDefault:""`
	AppleWWDRCertPEM        string `env:"APPLE_WWDR_CERT_PEM" envDefault:""`
	AppleSignerCertPEM      string `env:"APPLE_SIGNER_CERT_PEM" envDefault:""`
	AppleSignerKeyPEM       string `env:"APPLE_SIGNER_KEY_PEM" envDefault:""`
	GoogleWalletIssuerID    string `env:"GOOGLE_WALLET_ISSUER_ID" envDefault:""`
	GoogleWalletServiceJSON string `env:"GOOGLE_WALLET_SERVICE_ACCOUNT_JSON" envDefault:""`
	FCMProjectID            string `env:"FCM_PROJECT_ID" envDefault:""`
	FCMServiceAccountJSON   string `env:"FCM_SERVICE_ACCOUNT_JSON" envDefault:""`
}

func Load() (Config, error) {
	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) Wallet() wallet.Config {
	return wallet.Config{
		ApplePassTypeID:          c.ApplePassTypeID,
		AppleTeamID:              c.AppleTeamID,
		AppleWWDRCertPEM:         c.AppleWWDRCertPEM,
		AppleSignerCertPEM:       c.AppleSignerCertPEM,
		AppleSignerKeyPEM:        c.AppleSignerKeyPEM,
		GoogleIssuerID:           c.GoogleWalletIssuerID,
		GoogleServiceAccountJSON: c.GoogleWalletServiceJSON,
	}
}
