// Package services holds eshopdrive's local state: settings (API key etc.,
// stored server-side only in a 0600 JSON file) and received webhook events.
package services

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/ecomdrive"
)

type Settings struct {
	Mode           string `json:"mode"` // "mock" (default) or "real"
	APIKey         string `json:"apiKey,omitempty"`
	BusinessID     string `json:"businessId,omitempty"`
	BaseURL        string `json:"baseUrl,omitempty"`
	WebhookSecret  string `json:"webhookSecret,omitempty"`
	AutocallSecret string `json:"autocallSecret,omitempty"`
}

func (s Settings) Real() bool {
	return s.Mode == "real" && s.APIKey != "" && s.BusinessID != ""
}

// MaskedKey is safe to show in the UI; the full key never leaves the server.
func (s Settings) MaskedKey() string {
	if s.APIKey == "" {
		return ""
	}
	if len(s.APIKey) <= 8 {
		return "••••"
	}
	return s.APIKey[:4] + "••••••••" + s.APIKey[len(s.APIKey)-4:]
}

type Event struct {
	ID         string          `json:"id"`
	Type       string          `json:"type"`
	Source     string          `json:"source"` // order-status | autocall
	ReceivedAt time.Time       `json:"receivedAt"`
	Payload    json.RawMessage `json:"payload"`
}

type Services struct {
	mu       *sync.Mutex
	dir      string
	settings Settings
	events   []Event
	seen     map[string]bool
	auth     adminAuth
	attempts map[string]*loginAttempt
	Mock     *ecomdrive.Mock
}

func New(env *config.Env, app *laravel.App) Services {
	dir := os.Getenv("ESHOPDRIVE_DATA_DIR")
	if dir == "" {
		dir = filepath.Join("storage", "app")
	}
	s := &Services{mu: &sync.Mutex{}, dir: dir, seen: map[string]bool{}, Mock: ecomdrive.NewMock()}
	s.settings = Settings{Mode: "mock", BaseURL: ecomdrive.DefaultBaseURL}
	_ = os.MkdirAll(dir, 0o700)
	if raw, err := os.ReadFile(filepath.Join(dir, "settings.json")); err == nil {
		_ = json.Unmarshal(raw, &s.settings)
	}
	if raw, err := os.ReadFile(filepath.Join(dir, "events.json")); err == nil {
		_ = json.Unmarshal(raw, &s.events)
		for _, e := range s.events {
			s.seen[e.Source+":"+e.ID] = true
		}
	}
	return *s
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

func (s *Services) Settings() Settings {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.settings
}

func (s *Services) SaveSettings(next Settings) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	// Blank secret fields mean "keep the existing value" (UI never shows them).
	if next.APIKey == "" {
		next.APIKey = s.settings.APIKey
	}
	if next.WebhookSecret == "" {
		next.WebhookSecret = s.settings.WebhookSecret
	}
	if next.AutocallSecret == "" {
		next.AutocallSecret = s.settings.AutocallSecret
	}
	if next.BaseURL == "" {
		next.BaseURL = ecomdrive.DefaultBaseURL
	}
	if next.Mode != "real" {
		next.Mode = "mock"
	}
	s.settings = next
	raw, err := json.MarshalIndent(next, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return err
	}
	tmp := filepath.Join(s.dir, "settings.json.tmp")
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(s.dir, "settings.json"))
}

// Client builds the EcomDrive client for the current mode. Mock mode talks to
// the in-process mock (no network). Real mode needs API key + businessId.
func (s *Services) Client() (*ecomdrive.Client, error) {
	set := s.Settings()
	if set.Mode == "real" {
		if set.APIKey == "" || set.BusinessID == "" {
			return nil, errors.New("real mode needs API key + businessId in Settings")
		}
		return ecomdrive.New(set.BaseURL, set.APIKey, set.BusinessID), nil
	}
	c := ecomdrive.New("http://mock.local/api/external", "mock-key", "mock-business")
	c.HTTP = &http.Client{Transport: s.Mock.Transport(), Timeout: 10 * time.Second}
	return c, nil
}

// AddEvent stores a webhook event, deduping on (source, event id).
// Returns false when it was a duplicate delivery.
func (s *Services) AddEvent(e Event) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := e.Source + ":" + e.ID
	if e.ID != "" && s.seen[key] {
		return false
	}
	s.seen[key] = true
	s.events = append([]Event{e}, s.events...)
	if len(s.events) > 500 {
		s.events = s.events[:500]
	}
	if raw, err := json.Marshal(s.events); err == nil {
		_ = os.MkdirAll(s.dir, 0o700)
		_ = os.WriteFile(filepath.Join(s.dir, "events.json"), raw, 0o600)
	}
	return true
}

func (s *Services) Events() []Event {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Event, len(s.events))
	copy(out, s.events)
	return out
}

func MaskSecret(v string) string {
	if v == "" {
		return "(not set)"
	}
	return strings.Repeat("•", 8)
}
