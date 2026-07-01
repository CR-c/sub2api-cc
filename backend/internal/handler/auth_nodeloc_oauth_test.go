package handler

import (
	"net/url"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

func TestBuildNodelocAuthorizeURLUsesConfiguredRedirectAndState(t *testing.T) {
	authURL, err := buildNodelocAuthorizeURL(config.NodelocConnectConfig{
		ClientID:     "client-123",
		AuthorizeURL: "https://www.nodeloc.com/oauth-provider/authorize",
		RedirectURL:  "https://www.735678.xyz/admin/dashboard",
		Scopes:       "openid profile",
	}, "state-123")
	require.NoError(t, err)

	parsed, err := url.Parse(authURL)
	require.NoError(t, err)
	require.Equal(t, "https", parsed.Scheme)
	require.Equal(t, "www.nodeloc.com", parsed.Host)
	require.Equal(t, "/oauth-provider/authorize", parsed.Path)
	require.Equal(t, "client-123", parsed.Query().Get("client_id"))
	require.Equal(t, "https://www.735678.xyz/admin/dashboard", parsed.Query().Get("redirect_uri"))
	require.Equal(t, "code", parsed.Query().Get("response_type"))
	require.Equal(t, "state-123", parsed.Query().Get("state"))
	require.Equal(t, "openid profile", parsed.Query().Get("scope"))
}

func TestBuildNodelocAuthorizeURLRejectsInsecureEndpoint(t *testing.T) {
	_, err := buildNodelocAuthorizeURL(config.NodelocConnectConfig{
		ClientID:     "client-123",
		AuthorizeURL: "http://www.nodeloc.com/oauth-provider/authorize",
		RedirectURL:  "https://www.735678.xyz/admin/dashboard",
	}, "state-123")
	require.Error(t, err)
}

func TestNodelocParseUserInfoUsesSyntheticEmailSafeSubject(t *testing.T) {
	email, username, subject, displayName, avatarURL, err := nodelocParseUserInfo(`{
		"sub": "user_123",
		"email": "real@example.com",
		"preferred_username": "alice",
		"name": "Alice",
		"picture": "https://cdn.example.com/avatar.png"
	}`)
	require.NoError(t, err)
	require.Equal(t, "real@example.com", email)
	require.Equal(t, "alice", username)
	require.Equal(t, "user_123", subject)
	require.Equal(t, "Alice", displayName)
	require.Equal(t, "https://cdn.example.com/avatar.png", avatarURL)
	require.Equal(t, "nodeloc-user_123@nodeloc-connect.invalid", nodelocSyntheticEmail(subject))
}

func TestNodelocParseUserInfoRejectsUnsafeSubject(t *testing.T) {
	_, _, _, _, _, err := nodelocParseUserInfo(`{"sub":"user@example.com"}`)
	require.Error(t, err)

	tooLong := strings.Repeat("a", nodelocOAuthMaxSubjectLen+1)
	_, _, _, _, _, err = nodelocParseUserInfo(`{"sub":"` + tooLong + `"}`)
	require.Error(t, err)
}
