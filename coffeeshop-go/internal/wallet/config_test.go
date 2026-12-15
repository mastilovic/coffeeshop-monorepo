package wallet_test

import (
	"testing"

	"github.com/mastilovic/coffeeshop-go/internal/wallet"
)

func TestConfig_IssuanceEnabled_OffWithoutCredentials(t *testing.T) {
	cfg := wallet.Config{}
	if cfg.IssuanceEnabled() {
		t.Fatal("expected issuance disabled when Apple and Google credentials are missing")
	}
}

func TestConfig_IssuanceEnabled_OnWithAppleCredentials(t *testing.T) {
	cfg := wallet.Config{
		ApplePassTypeID:    "pass.com.example.stamp",
		AppleTeamID:        "TEAMID12",
		AppleWWDRCertPEM:   "-----BEGIN CERTIFICATE-----\nWWDR\n-----END CERTIFICATE-----",
		AppleSignerCertPEM: "-----BEGIN CERTIFICATE-----\nSIGNER\n-----END CERTIFICATE-----",
		AppleSignerKeyPEM:  "-----BEGIN PRIVATE KEY-----\nKEY\n-----END PRIVATE KEY-----",
	}
	if !cfg.IssuanceEnabled() {
		t.Fatal("expected issuance enabled when Apple credentials are present")
	}
	if !cfg.AppleEnabled() {
		t.Fatal("expected AppleEnabled true")
	}
	if cfg.GoogleEnabled() {
		t.Fatal("expected GoogleEnabled false without Google credentials")
	}
}

func TestConfig_IssuanceEnabled_OnWithGoogleCredentials(t *testing.T) {
	cfg := wallet.Config{
		GoogleIssuerID:           "issuer-123",
		GoogleServiceAccountJSON: `{"type":"service_account","client_email":"a@b.c"}`,
	}
	if !cfg.IssuanceEnabled() {
		t.Fatal("expected issuance enabled when Google credentials are present")
	}
	if !cfg.GoogleEnabled() {
		t.Fatal("expected GoogleEnabled true")
	}
	if cfg.AppleEnabled() {
		t.Fatal("expected AppleEnabled false without Apple credentials")
	}
}

func TestConfig_IssuanceEnabled_PartialAppleCredentialsStayOff(t *testing.T) {
	cfg := wallet.Config{
		ApplePassTypeID: "pass.com.example.stamp",
		AppleTeamID:     "TEAMID12",
	}
	if cfg.IssuanceEnabled() {
		t.Fatal("expected issuance disabled when Apple credentials are incomplete")
	}
}
