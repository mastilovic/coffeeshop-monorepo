package wallet_test

import (
	"strings"
	"testing"

	"github.com/mastilovic/coffeeshop-go/internal/wallet"
)

func TestBuildStampPassFields(t *testing.T) {
	fields := wallet.BuildStampPassFields(wallet.StampPassInput{
		ShopName:       "Test Cafe",
		Serial:         "abc123serial",
		StampsCount:    3,
		StampsRequired: 8,
		AuthToken:      "token-xyz",
		PassTypeID:     "pass.com.example.stamp",
		TeamID:         "TEAMID12",
	})

	if fields.Description != "Test Cafe stamp card" {
		t.Fatalf("description=%q", fields.Description)
	}
	if fields.SerialNumber != "abc123serial" {
		t.Fatalf("serial=%q", fields.SerialNumber)
	}
	if fields.BarcodeMessage != "abc123serial" {
		t.Fatalf("barcode=%q", fields.BarcodeMessage)
	}
	if !strings.Contains(fields.StampProgress, "3") || !strings.Contains(fields.StampProgress, "8") {
		t.Fatalf("progress=%q", fields.StampProgress)
	}
	if fields.OrganizationName != "Test Cafe" {
		t.Fatalf("org=%q", fields.OrganizationName)
	}
	if fields.AuthenticationToken != "token-xyz" {
		t.Fatalf("auth token missing")
	}
}

func TestBuildApplePassJSON_IncludesStoreFields(t *testing.T) {
	fields := wallet.BuildStampPassFields(wallet.StampPassInput{
		ShopName:       "Bean Spot",
		Serial:         "serial-1",
		StampsCount:    1,
		StampsRequired: 5,
		AuthToken:      "auth",
		PassTypeID:     "pass.com.example.stamp",
		TeamID:         "TEAMID12",
		WebServiceURL:  "https://api.example.com/api/v2/wallet/apple",
	})
	raw, err := wallet.BuildApplePassJSON(fields)
	if err != nil {
		t.Fatalf("BuildApplePassJSON: %v", err)
	}
	s := string(raw)
	for _, want := range []string{"Bean Spot", "serial-1", "pass.com.example.stamp", "TEAMID12", "1 / 5"} {
		if !strings.Contains(s, want) {
			t.Fatalf("pass JSON missing %q in %s", want, s)
		}
	}
}

func TestBuildGooglePassObject_MapsProgress(t *testing.T) {
	obj := wallet.BuildGooglePassObject(wallet.StampPassInput{
		ShopName:       "Bean Spot",
		Serial:         "serial-1",
		StampsCount:    2,
		StampsRequired: 6,
		GoogleIssuerID: "issuer-9",
		GoogleClassID:  "stamp",
	})
	if obj.ID != "issuer-9.serial-1" {
		t.Fatalf("id=%q", obj.ID)
	}
	if !strings.Contains(obj.LoyaltyPoints.Balance.String, "2") {
		t.Fatalf("balance=%q", obj.LoyaltyPoints.Balance.String)
	}
	if obj.Barcode.Value != "serial-1" {
		t.Fatalf("barcode=%q", obj.Barcode.Value)
	}
}
