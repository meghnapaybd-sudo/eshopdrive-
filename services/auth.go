package services

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// Admin auth: a single admin account. Only a bcrypt hash is stored, in
// storage/app/auth.json (0600, gitignored). On first boot, if auth.json is
// absent and ESHOPDRIVE_ADMIN_PASSWORD is set, the hash is created from it
// (the env value itself is never stored by the app).
type adminAuth struct {
	Username string `json:"username"`
	Hash     string `json:"hash"`
}

type loginAttempt struct {
	failures int
	lockedTo time.Time
	lastFail time.Time
}

const (
	maxLoginFailures = 5
	loginLockout     = 15 * time.Minute
)

func (s *Services) authPath() string { return filepath.Join(s.dir, "auth.json") }

func (s *Services) loadAuthLocked() (adminAuth, bool) {
	if s.auth.Hash != "" {
		return s.auth, true
	}
	if raw, err := os.ReadFile(s.authPath()); err == nil {
		var a adminAuth
		if json.Unmarshal(raw, &a) == nil && a.Hash != "" {
			s.auth = a
			return a, true
		}
	}
	if pw := os.Getenv("ESHOPDRIVE_ADMIN_PASSWORD"); pw != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
		if err == nil {
			a := adminAuth{Username: "admin", Hash: string(hash)}
			if s.saveAuthLocked(a) == nil {
				s.auth = a
				return a, true
			}
		}
	}
	return adminAuth{}, false
}

func (s *Services) saveAuthLocked(a adminAuth) error {
	raw, err := json.MarshalIndent(a, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return err
	}
	tmp := s.authPath() + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.authPath())
}

// AuthConfigured reports whether an admin account exists yet.
func (s *Services) AuthConfigured() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.loadAuthLocked()
	return ok
}

var ErrLoginLocked = errors.New("too many failed attempts — try again in 15 minutes")
var ErrBadCredentials = errors.New("invalid username or password")

// CheckLogin verifies credentials with per-IP+username lockout after
// repeated failures. key identifies the caller (IP).
func (s *Services) CheckLogin(key, username, password string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.attempts == nil {
		s.attempts = map[string]*loginAttempt{}
	}
	att := s.attempts[key]
	if att != nil && time.Now().Before(att.lockedTo) {
		return ErrLoginLocked
	}
	a, ok := s.loadAuthLocked()
	valid := false
	if ok && subtle.ConstantTimeCompare([]byte(username), []byte(a.Username)) == 1 {
		valid = bcrypt.CompareHashAndPassword([]byte(a.Hash), []byte(password)) == nil
	} else {
		// Spend comparable time on unknown users / unconfigured auth.
		_ = bcrypt.CompareHashAndPassword([]byte("$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy"), []byte(password))
	}
	if valid {
		delete(s.attempts, key)
		return nil
	}
	if att == nil {
		att = &loginAttempt{}
		s.attempts[key] = att
	}
	if time.Since(att.lastFail) > loginLockout {
		att.failures = 0
	}
	att.failures++
	att.lastFail = time.Now()
	if att.failures >= maxLoginFailures {
		att.lockedTo = time.Now().Add(loginLockout)
		att.failures = 0
		return ErrLoginLocked
	}
	return ErrBadCredentials
}

// ChangePassword verifies the current password and stores a new bcrypt hash.
func (s *Services) ChangePassword(current, next string) error {
	if len(next) < 12 {
		return errors.New("new password must be at least 12 characters")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.loadAuthLocked()
	if !ok || bcrypt.CompareHashAndPassword([]byte(a.Hash), []byte(current)) != nil {
		return ErrBadCredentials
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(next), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	a.Hash = string(hash)
	if err := s.saveAuthLocked(a); err != nil {
		return err
	}
	s.auth = a
	return nil
}
