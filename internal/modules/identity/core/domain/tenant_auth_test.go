package domain

import (
	"context"
	"testing"
)

func TestAuthenticateTenant(t *testing.T) {
	svc := NewService()
	ctx := context.Background()

	t.Run("rejects empty credentials", func(t *testing.T) {
		if _, err := svc.AuthenticateTenant(ctx, "", ""); err != ErrInvalidCredentials {
			t.Fatalf("want ErrInvalidCredentials, got %v", err)
		}
	})
	t.Run("rejects empty secret", func(t *testing.T) {
		if _, err := svc.AuthenticateTenant(ctx, "tenant-123", ""); err != ErrInvalidCredentials {
			t.Fatalf("want ErrInvalidCredentials, got %v", err)
		}
	})
	t.Run("issues token for valid input", func(t *testing.T) {
		tok, err := svc.AuthenticateTenant(ctx, "tenant-123", "a-sufficiently-long-secret-value")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if tok.Token == "" || tok.ExpiresIn <= 0 {
			t.Fatalf("bad token: %+v", tok)
		}
	})
}
