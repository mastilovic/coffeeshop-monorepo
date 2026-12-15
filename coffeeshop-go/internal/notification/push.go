package notification

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// PushSender delivers an OS push. Implementations must not be required for inbox persistence.
type PushSender interface {
	Send(ctx context.Context, tokens []string, title, body, deepLink string) error
}

// RecordingSender records delivery attempts for tests.
type RecordingSender struct {
	mu    sync.Mutex
	Calls []PushCall
}

type PushCall struct {
	Tokens   []string
	Title    string
	Body     string
	DeepLink string
}

func (s *RecordingSender) Send(_ context.Context, tokens []string, title, body, deepLink string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	copied := append([]string(nil), tokens...)
	s.Calls = append(s.Calls, PushCall{Tokens: copied, Title: title, Body: body, DeepLink: deepLink})
	return nil
}

func (s *RecordingSender) CallCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.Calls)
}

// FCMSender sends via Firebase Cloud Messaging HTTP v1.
// Missing project id or service-account JSON skips the send and returns nil.
type FCMSender struct {
	ProjectID       string
	CredentialsJSON string
	Client          *http.Client
}

func NewPushSender(projectID, credentialsJSON string) PushSender {
	return &FCMSender{
		ProjectID:       projectID,
		CredentialsJSON: credentialsJSON,
		Client:          &http.Client{Timeout: 10 * time.Second},
	}
}

func (s *FCMSender) Send(ctx context.Context, tokens []string, title, body, deepLink string) error {
	if s == nil || strings.TrimSpace(s.ProjectID) == "" || strings.TrimSpace(s.CredentialsJSON) == "" {
		slog.Info("push skipped: fcm credentials not configured")
		return nil
	}
	if len(tokens) == 0 {
		return nil
	}
	accessToken, err := s.accessToken(ctx)
	if err != nil {
		return err
	}
	client := s.Client
	if client == nil {
		client = http.DefaultClient
	}
	var lastErr error
	for _, token := range tokens {
		if err := s.sendOne(ctx, client, accessToken, token, title, body, deepLink); err != nil {
			slog.Warn("fcm send failed", "error", err)
			lastErr = err
		}
	}
	return lastErr
}

type serviceAccount struct {
	ClientEmail string `json:"client_email"`
	PrivateKey  string `json:"private_key"`
	TokenURI    string `json:"token_uri"`
}

func (s *FCMSender) accessToken(ctx context.Context) (string, error) {
	var creds serviceAccount
	if err := json.Unmarshal([]byte(s.CredentialsJSON), &creds); err != nil {
		return "", fmt.Errorf("parse fcm credentials: %w", err)
	}
	if creds.ClientEmail == "" || creds.PrivateKey == "" {
		return "", fmt.Errorf("fcm credentials missing client_email or private_key")
	}
	tokenURI := creds.TokenURI
	if tokenURI == "" {
		tokenURI = "https://oauth2.googleapis.com/token"
	}
	key, err := jwt.ParseRSAPrivateKeyFromPEM([]byte(creds.PrivateKey))
	if err != nil {
		return "", fmt.Errorf("parse fcm private key: %w", err)
	}
	now := time.Now()
	claims := jwt.MapClaims{
		"iss":   creds.ClientEmail,
		"scope": "https://www.googleapis.com/auth/firebase.messaging",
		"aud":   tokenURI,
		"iat":   now.Unix(),
		"exp":   now.Add(time.Hour).Unix(),
	}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodRS256, claims).SignedString(key)
	if err != nil {
		return "", fmt.Errorf("sign fcm jwt: %w", err)
	}
	form := url.Values{
		"grant_type": {"urn:ietf:params:oauth:grant-type:jwt-bearer"},
		"assertion":  {signed},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURI, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	client := s.Client
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("fcm token exchange: %w", err)
	}
	defer resp.Body.Close()
	payload, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("fcm token exchange status %d", resp.StatusCode)
	}
	var body struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(payload, &body); err != nil {
		return "", fmt.Errorf("decode fcm token: %w", err)
	}
	if body.AccessToken == "" {
		return "", fmt.Errorf("fcm token response missing access_token")
	}
	return body.AccessToken, nil
}

func (s *FCMSender) sendOne(ctx context.Context, client *http.Client, accessToken, deviceToken, title, body, deepLink string) error {
	payload := map[string]interface{}{
		"message": map[string]interface{}{
			"token": deviceToken,
			"notification": map[string]string{
				"title": title,
				"body":  body,
			},
			"data": map[string]string{
				"deepLink": deepLink,
			},
		},
	}
	raw, _ := json.Marshal(payload)
	endpoint := fmt.Sprintf("https://fcm.googleapis.com/v1/projects/%s/messages:send", s.ProjectID)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("fcm status %d", resp.StatusCode)
	}
	return nil
}
