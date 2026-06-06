package googleauth

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/zishan044/mcp-server-google-calender/internal/config"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/calendar/v3"
	"google.golang.org/api/option"
)

func OAuthConfig(cfg *config.Config) (*oauth2.Config, error) {
	if cfg.GoogleClientID != "" && cfg.GoogleClientSecret != "" {
		return &oauth2.Config{
			ClientID:     cfg.GoogleClientID,
			ClientSecret: cfg.GoogleClientSecret,
			RedirectURL:  cfg.GoogleRedirectURL,
			Scopes:       []string{calendar.CalendarReadonlyScope},
			Endpoint:     google.Endpoint,
		}, nil
	}

	data, err := os.ReadFile(cfg.GoogleCredentialsFile)
	if err != nil {
		return nil, fmt.Errorf("read credentials file: %w", err)
	}

	oauthCfg, err := google.ConfigFromJSON(data, calendar.CalendarReadonlyScope)
	if err != nil {
		return nil, fmt.Errorf("parse credentials file: %w", err)
	}
	if oauthCfg.RedirectURL == "" {
		oauthCfg.RedirectURL = cfg.GoogleRedirectURL
	}

	return oauthCfg, nil
}

func TokenFromFile(path string) (*oauth2.Token, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	tok := &oauth2.Token{}
	if err := json.NewDecoder(f).Decode(tok); err != nil {
		return nil, err
	}
	return tok, nil
}

func SaveToken(path string, token *oauth2.Token) error {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()

	return json.NewEncoder(f).Encode(token)
}

func HTTPClient(ctx context.Context, cfg *config.Config) (*http.Client, error) {
	oauthCfg, err := OAuthConfig(cfg)
	if err != nil {
		return nil, err
	}

	tok, err := TokenFromFile(cfg.GoogleTokenFile)
	if err != nil {
		return nil, fmt.Errorf(
			"read token from %s: %w (run: go run ./cmd/auth)",
			cfg.GoogleTokenFile,
			err,
		)
	}

	return oauthCfg.Client(ctx, tok), nil
}

func NewCalendarService(ctx context.Context, cfg *config.Config) (*calendar.Service, error) {
	client, err := HTTPClient(ctx, cfg)
	if err != nil {
		return nil, err
	}

	svc, err := calendar.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		return nil, fmt.Errorf("create calendar service: %w", err)
	}
	return svc, nil
}
