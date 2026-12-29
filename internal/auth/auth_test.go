package auth

import (
	"errors"
	"strings"
	"testing"
)

func TestFormatUserError(t *testing.T) {
	cases := []struct {
		err  error
		want string
	}{
		{ErrMissingCredentials, "OAuth credentials file not found"},
		{ErrConsentDenied, "consent was denied"},
		{ErrTokenInvalid, "invalid or revoked"},
		{errors.New("boom"), "boom"},
	}
	for _, tc := range cases {
		got := FormatUserError(tc.err)
		if !strings.Contains(got, tc.want) {
			t.Fatalf("FormatUserError(%v) = %q, want substring %q", tc.err, got, tc.want)
		}
	}
}
