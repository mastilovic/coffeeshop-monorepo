package wallet

// Config holds Apple/Google Wallet signing and issuer credentials.
// Issuance is disabled unless a platform has a complete credential set.
type Config struct {
	ApplePassTypeID    string
	AppleTeamID        string
	AppleWWDRCertPEM   string
	AppleSignerCertPEM string
	AppleSignerKeyPEM  string

	GoogleIssuerID           string
	GoogleServiceAccountJSON string
}

func (c Config) AppleEnabled() bool {
	return c.ApplePassTypeID != "" &&
		c.AppleTeamID != "" &&
		c.AppleWWDRCertPEM != "" &&
		c.AppleSignerCertPEM != "" &&
		c.AppleSignerKeyPEM != ""
}

func (c Config) GoogleEnabled() bool {
	return c.GoogleIssuerID != "" && c.GoogleServiceAccountJSON != ""
}

// IssuanceEnabled is the feature flag for public enroll and pass issuance.
func (c Config) IssuanceEnabled() bool {
	return c.AppleEnabled() || c.GoogleEnabled()
}
