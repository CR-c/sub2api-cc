package config

import (
	"strings"
	"testing"
)

func TestValidateNodelocConnectRequiresClientSecretForPostAuth(t *testing.T) {
	cfg := nodelocMinimalConfigForValidation(t)
	cfg.Nodeloc = NodelocConnectConfig{
		Enabled:             true,
		ClientID:            "client-123",
		ClientSecret:        "",
		AuthorizeURL:        "https://www.nodeloc.com/oauth-provider/authorize",
		TokenURL:            "https://www.nodeloc.com/oauth-provider/token",
		UserInfoURL:         "https://www.nodeloc.com/oauth-provider/userinfo",
		RedirectURL:         "https://www.735678.xyz/admin/dashboard",
		FrontendRedirectURL: "/admin/dashboard",
		TokenAuthMethod:     "client_secret_post",
	}

	err := cfg.Validate()
	if err == nil {
		t.Fatalf("Validate() expected nodeloc client_secret error")
	}
	if !strings.Contains(err.Error(), "nodeloc_connect.client_secret") {
		t.Fatalf("Validate() error = %v, want nodeloc client_secret error", err)
	}
}

func TestValidateNodelocConnectAcceptsDashboardRedirect(t *testing.T) {
	cfg := nodelocMinimalConfigForValidation(t)
	cfg.Nodeloc = NodelocConnectConfig{
		Enabled:             true,
		ClientID:            "client-123",
		ClientSecret:        "secret-123",
		AuthorizeURL:        "https://www.nodeloc.com/oauth-provider/authorize",
		TokenURL:            "https://www.nodeloc.com/oauth-provider/token",
		UserInfoURL:         "https://www.nodeloc.com/oauth-provider/userinfo",
		RedirectURL:         "https://www.735678.xyz/admin/dashboard",
		FrontendRedirectURL: "/admin/dashboard",
		TokenAuthMethod:     "client_secret_post",
	}

	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate() unexpected error: %v", err)
	}
}

func nodelocMinimalConfigForValidation(t *testing.T) *Config {
	t.Helper()
	resetViperWithJWTSecret(t)
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	return cfg
}
