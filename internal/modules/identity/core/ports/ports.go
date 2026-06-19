package ports

import "context"

type TenantAuthenticator interface {
	AuthenticateTenant(ctx context.Context, tenantID, clientSecret string) (TenantToken, error)
}

type TenantToken struct {
	Token     string
	ExpiresIn int
}
