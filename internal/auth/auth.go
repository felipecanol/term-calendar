// Package auth handles Google OAuth2 desktop sign-in and token persistence.
package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/calendar/v3"

	"term_calendar/internal/config"
)

var (
	// ErrMissingCredentials is returned when credentials.json is absent.
	ErrMissingCredentials = errors.New("OAuth credentials file not found; place your Google Desktop client credentials.json under the app config directory (see README)")
	// ErrConsentDenied is returned when the user denies OAuth consent.
	ErrConsentDenied = errors.New("Google OAuth consent was denied; Calendar access is required")
	// ErrTokenInvalid is returned when stored tokens cannot be refreshed.
	ErrTokenInvalid = errors.New("stored Google credentials are invalid or revoked; sign-in is required again")
)

// Client returns an HTTP client authenticated for Google Calendar read-only access.
func Client(ctx context.Context, paths config.Paths) (*http.Client, error) {
	cfg, err := loadOAuthConfig(paths.Credentials)
	if err != nil {
		return nil, err
	}

	tok, err := loadToken(paths.Token)
	if err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("read token: %w", err)
	}

	if tok == nil {
		tok, err = login(ctx, cfg)
		if err != nil {
			return nil, err
		}
		if err := saveToken(paths.Token, tok); err != nil {
			return nil, err
		}
	}

	ts := cfg.TokenSource(ctx, tok)
	fresh, err := ts.Token()
	if err != nil {
		_ = os.Remove(paths.Token)
		return nil, fmt.Errorf("%w: %v", ErrTokenInvalid, err)
	}
	if fresh.AccessToken != tok.AccessToken || fresh.RefreshToken != tok.RefreshToken {
		_ = saveToken(paths.Token, fresh)
	}

	return oauth2.NewClient(ctx, cfg.TokenSource(ctx, fresh)), nil
}

func loadOAuthConfig(credentialsPath string) (*oauth2.Config, error) {
	data, err := os.ReadFile(credentialsPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("%w: %s", ErrMissingCredentials, credentialsPath)
		}
		return nil, fmt.Errorf("read credentials: %w", err)
	}
	cfg, err := google.ConfigFromJSON(data, calendar.CalendarReadonlyScope)
	if err != nil {
		return nil, fmt.Errorf("parse OAuth credentials: %w", err)
	}
	return cfg, nil
}

func loadToken(path string) (*oauth2.Token, error) {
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

func saveToken(path string, tok *oauth2.Token) error {
	if err := config.EnsureDir(); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return fmt.Errorf("write token: %w", err)
	}
	defer f.Close()
	return json.NewEncoder(f).Encode(tok)
}

func login(ctx context.Context, cfg *oauth2.Config) (*oauth2.Token, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("start OAuth loopback listener: %w", err)
	}
	defer ln.Close()

	port := ln.Addr().(*net.TCPAddr).Port
	cfg.RedirectURL = fmt.Sprintf("http://127.0.0.1:%d/oauth2/callback", port)

	codeCh := make(chan string, 1)
	errCh := make(chan error, 1)

	mux := http.NewServeMux()
	mux.HandleFunc("/oauth2/callback", func(w http.ResponseWriter, r *http.Request) {
		if errParam := r.URL.Query().Get("error"); errParam != "" {
			msg := ErrConsentDenied.Error()
			_, _ = fmt.Fprint(w, msg)
			errCh <- ErrConsentDenied
			return
		}
		code := r.URL.Query().Get("code")
		if code == "" {
			http.Error(w, "missing code", http.StatusBadRequest)
			errCh <- errors.New("OAuth callback missing authorization code")
			return
		}
		_, _ = fmt.Fprint(w, "Sign-in complete. You can close this browser tab and return to the terminal.")
		codeCh <- code
	})

	srv := &http.Server{Handler: mux}
	go func() {
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	authURL := cfg.AuthCodeURL("state-token", oauth2.AccessTypeOffline, oauth2.ApprovalForce)
	fmt.Fprintf(os.Stderr, "Opening browser for Google sign-in...\nIf it does not open, visit:\n%s\n", authURL)
	_ = openBrowser(authURL)

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case err := <-errCh:
		return nil, err
	case code := <-codeCh:
		tok, err := cfg.Exchange(ctx, code)
		if err != nil {
			return nil, fmt.Errorf("exchange authorization code: %w", err)
		}
		return tok, nil
	case <-time.After(5 * time.Minute):
		return nil, errors.New("timed out waiting for Google OAuth consent")
	}
}

func openBrowser(url string) error {
	return exec.Command("open", url).Start()
}

// FormatUserError returns an English message suitable for printing to the user.
func FormatUserError(err error) string {
	switch {
	case errors.Is(err, ErrMissingCredentials):
		return err.Error()
	case errors.Is(err, ErrConsentDenied):
		return err.Error()
	case errors.Is(err, ErrTokenInvalid):
		return err.Error()
	default:
		return err.Error()
	}
}
