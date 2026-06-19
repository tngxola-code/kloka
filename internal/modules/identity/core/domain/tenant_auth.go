package domain

import (
	"context"
	"errors"

	"github.com/tngxola/kloka/internal/modules/identity/core/ports"
)

var ErrInvalidCredentials = errors.New("invalid tenant credentials")

type Service struct{}

func NewService() *Service { return &Service{} }

func (s *Service) AuthenticateTenant(ctx context.Context, tenantID, clientSecret string) (ports.TenantToken, error) {
	if tenantID == "" || clientSecret == "" {
		return ports.TenantToken{}, ErrInvalidCredentials
	}
	return ports.TenantToken{Token: "STUB_TENANT_JWT", ExpiresIn: 900}, nil
}
