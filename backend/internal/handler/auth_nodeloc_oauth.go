package handler

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/config"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/oauth"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/imroc/req/v3"
	"github.com/tidwall/gjson"
)

const (
	nodelocOAuthCookiePath        = "/api/v1/auth/oauth/nodeloc"
	nodelocOAuthStateCookieName   = "nodeloc_oauth_state"
	nodelocOAuthRedirectCookie    = "nodeloc_oauth_redirect"
	nodelocOAuthCookieMaxAgeSec   = 10 * 60
	nodelocOAuthDefaultRedirectTo = "/admin/dashboard"
	nodelocOAuthMaxSubjectLen     = 64 - len("nodeloc-")
)

type nodelocTokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int64  `json:"expires_in"`
	Scope       string `json:"scope,omitempty"`
	IDToken     string `json:"id_token,omitempty"`
}

type nodelocCallbackRequest struct {
	Code  string `json:"code" binding:"required"`
	State string `json:"state" binding:"required"`
}

// NodelocOAuthStart starts Nodeloc OAuth login.
// GET /api/v1/auth/oauth/nodeloc/start?redirect=/admin/dashboard
func (h *AuthHandler) NodelocOAuthStart(c *gin.Context) {
	cfg, err := h.getNodelocOAuthConfig(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	state, err := oauth.GenerateState()
	if err != nil {
		response.ErrorFrom(c, infraerrors.InternalServer("OAUTH_STATE_GEN_FAILED", "failed to generate oauth state").WithCause(err))
		return
	}

	redirectTo := sanitizeFrontendRedirectPath(c.Query("redirect"))
	if redirectTo == "" {
		redirectTo = nodelocOAuthDefaultRedirectTo
	}

	secureCookie := isRequestHTTPS(c)
	nodelocSetCookie(c, nodelocOAuthStateCookieName, encodeCookieValue(state), secureCookie)
	nodelocSetCookie(c, nodelocOAuthRedirectCookie, encodeCookieValue(redirectTo), secureCookie)
	captureOAuthPromoCode(c, secureCookie)

	authURL, err := buildNodelocAuthorizeURL(cfg, state)
	if err != nil {
		response.ErrorFrom(c, infraerrors.InternalServer("OAUTH_BUILD_URL_FAILED", "failed to build oauth authorization url").WithCause(err))
		return
	}

	c.Redirect(http.StatusFound, authURL)
}

// NodelocOAuthCallback exchanges the frontend callback code for local tokens.
// POST /api/v1/auth/oauth/nodeloc/callback
func (h *AuthHandler) NodelocOAuthCallback(c *gin.Context) {
	cfg, cfgErr := h.getNodelocOAuthConfig(c.Request.Context())
	if cfgErr != nil {
		response.ErrorFrom(c, cfgErr)
		return
	}

	var reqBody nodelocCallbackRequest
	if err := c.ShouldBindJSON(&reqBody); err != nil {
		response.ErrorFrom(c, infraerrors.BadRequest("INVALID_REQUEST", "invalid nodeloc oauth callback request").WithCause(err))
		return
	}
	code := strings.TrimSpace(reqBody.Code)
	state := strings.TrimSpace(reqBody.State)
	if code == "" || state == "" {
		response.ErrorFrom(c, infraerrors.BadRequest("MISSING_OAUTH_PARAMS", "missing code/state"))
		return
	}

	secureCookie := isRequestHTTPS(c)
	defer func() {
		nodelocClearCookie(c, nodelocOAuthStateCookieName, secureCookie)
		nodelocClearCookie(c, nodelocOAuthRedirectCookie, secureCookie)
		clearOAuthPromoCodeCookie(c, secureCookie)
	}()

	expectedState, err := readCookieDecoded(c, nodelocOAuthStateCookieName)
	if err != nil || expectedState == "" || state != expectedState {
		response.ErrorFrom(c, infraerrors.Unauthorized("INVALID_OAUTH_STATE", "invalid oauth state"))
		return
	}

	redirectTo, _ := readCookieDecoded(c, nodelocOAuthRedirectCookie)
	redirectTo = sanitizeFrontendRedirectPath(redirectTo)
	if redirectTo == "" {
		redirectTo = nodelocOAuthDefaultRedirectTo
	}

	tokenResp, err := nodelocExchangeCode(c.Request.Context(), cfg, code)
	if err != nil {
		log.Printf("[Nodeloc OAuth] token exchange failed: %v", err)
		response.ErrorFrom(c, infraerrors.ServiceUnavailable("OAUTH_TOKEN_EXCHANGE_FAILED", "failed to exchange nodeloc oauth code").WithCause(err))
		return
	}

	email, username, subject, displayName, avatarURL, err := nodelocFetchUserInfo(c.Request.Context(), cfg, tokenResp)
	if err != nil {
		log.Printf("[Nodeloc OAuth] userinfo fetch failed: %v", err)
		response.ErrorFrom(c, infraerrors.ServiceUnavailable("OAUTH_USERINFO_FAILED", "failed to fetch nodeloc user info").WithCause(err))
		return
	}
	compatEmail := strings.TrimSpace(email)
	email = nodelocSyntheticEmail(subject)
	if username == "" {
		username = nodelocFallbackUsername(subject)
	}

	identityKey := service.PendingAuthIdentityKey{
		ProviderType:    "nodeloc",
		ProviderKey:     "nodeloc",
		ProviderSubject: subject,
	}
	upstreamClaims := map[string]any{
		"email":                  email,
		"username":               username,
		"subject":                subject,
		"suggested_display_name": displayName,
		"suggested_avatar_url":   avatarURL,
	}
	if compatEmail != "" && !strings.EqualFold(strings.TrimSpace(compatEmail), strings.TrimSpace(email)) {
		upstreamClaims["compat_email"] = compatEmail
	}

	existingIdentityUser, err := h.findOAuthIdentityUser(c.Request.Context(), identityKey)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if existingIdentityUser != nil {
		email = strings.TrimSpace(existingIdentityUser.Email)
		if email == "" {
			response.ErrorFrom(c, infraerrors.InternalServer("OAUTH_IDENTITY_INVALID", "nodeloc identity owner is invalid"))
			return
		}
		if strings.TrimSpace(existingIdentityUser.Username) != "" {
			username = existingIdentityUser.Username
		}
		if h.isBackendModeEnabled(c.Request.Context()) && existingIdentityUser.Role != service.RoleAdmin {
			response.ErrorFrom(c, infraerrors.Forbidden("BACKEND_MODE_ADMIN_ONLY", "Backend mode is active. Only admin login is allowed."))
			return
		}
	} else if err := h.ensureBackendModeAllowsNewUserLogin(c.Request.Context()); err != nil {
		response.ErrorFrom(c, err)
		return
	}

	tokenPair, user, err := h.authService.LoginOrRegisterOAuthWithTokenPairAndPromoCode(
		c.Request.Context(),
		email,
		username,
		"",
		"",
		readOAuthPromoCode(c),
		"nodeloc",
	)
	if err != nil {
		if errors.Is(err, service.ErrOAuthInvitationRequired) {
			response.ErrorFrom(c, service.ErrOAuthInvitationRequired)
			return
		}
		response.ErrorFrom(c, err)
		return
	}
	if existingIdentityUser == nil {
		if err := applyPendingOAuthBinding(
			c.Request.Context(),
			h.entClient(),
			h.authService,
			h.userService,
			&dbent.PendingAuthSession{
				Intent:                 oauthIntentLogin,
				ProviderType:           identityKey.ProviderType,
				ProviderKey:            identityKey.ProviderKey,
				ProviderSubject:        identityKey.ProviderSubject,
				ResolvedEmail:          email,
				UpstreamIdentityClaims: upstreamClaims,
			},
			nil,
			&user.ID,
			true,
			false,
		); err != nil {
			respondPendingOAuthBindingApplyError(c, err)
			return
		}
	} else if existingIdentityUser.ID != user.ID {
		response.ErrorFrom(c, infraerrors.Conflict("OAUTH_IDENTITY_CONFLICT", "nodeloc identity is already bound to another user"))
		return
	}
	h.authService.RecordSuccessfulLogin(c.Request.Context(), user.ID)

	c.JSON(http.StatusOK, gin.H{
		"access_token":  tokenPair.AccessToken,
		"refresh_token": tokenPair.RefreshToken,
		"expires_in":    tokenPair.ExpiresIn,
		"token_type":    "Bearer",
		"redirect":      redirectTo,
	})
}

func (h *AuthHandler) getNodelocOAuthConfig(ctx context.Context) (config.NodelocConnectConfig, error) {
	if h == nil || h.cfg == nil {
		return config.NodelocConnectConfig{}, infraerrors.ServiceUnavailable("CONFIG_NOT_READY", "config not loaded")
	}
	cfg := h.cfg.Nodeloc
	if !cfg.Enabled {
		return config.NodelocConnectConfig{}, infraerrors.NotFound("OAUTH_DISABLED", "nodeloc oauth login is disabled")
	}
	if strings.TrimSpace(cfg.ClientID) == "" || strings.TrimSpace(cfg.ClientSecret) == "" {
		return config.NodelocConnectConfig{}, infraerrors.InternalServer("OAUTH_CONFIG_INVALID", "nodeloc oauth client is not configured")
	}
	if strings.TrimSpace(cfg.RedirectURL) == "" {
		return config.NodelocConnectConfig{}, infraerrors.InternalServer("OAUTH_CONFIG_INVALID", "nodeloc oauth redirect url is not configured")
	}
	return cfg, nil
}

func buildNodelocAuthorizeURL(cfg config.NodelocConnectConfig, state string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(cfg.AuthorizeURL))
	if err != nil {
		return "", err
	}
	if u.Scheme != "https" {
		return "", fmt.Errorf("authorize url must use https")
	}
	q := u.Query()
	q.Set("client_id", cfg.ClientID)
	q.Set("redirect_uri", cfg.RedirectURL)
	q.Set("response_type", "code")
	q.Set("state", state)
	if scopes := strings.TrimSpace(cfg.Scopes); scopes != "" {
		q.Set("scope", scopes)
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func nodelocExchangeCode(ctx context.Context, cfg config.NodelocConnectConfig, code string) (*nodelocTokenResponse, error) {
	client := req.C().SetTimeout(30 * time.Second)
	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("client_id", cfg.ClientID)
	form.Set("code", code)
	form.Set("redirect_uri", cfg.RedirectURL)

	r := client.R().
		SetContext(ctx).
		SetHeader("Accept", "application/json")

	switch strings.ToLower(strings.TrimSpace(cfg.TokenAuthMethod)) {
	case "", "client_secret_post":
		form.Set("client_secret", cfg.ClientSecret)
	case "client_secret_basic":
		r.SetBasicAuth(cfg.ClientID, cfg.ClientSecret)
	case "none":
	default:
		return nil, fmt.Errorf("unsupported token auth method: %s", cfg.TokenAuthMethod)
	}

	resp, err := r.SetFormDataFromValues(form).Post(cfg.TokenURL)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("token exchange status=%d body=%s", resp.StatusCode, truncateLogValue(resp.String(), 1024))
	}

	var token nodelocTokenResponse
	if err := resp.UnmarshalJson(&token); err != nil {
		return nil, err
	}
	if strings.TrimSpace(token.AccessToken) == "" {
		return nil, fmt.Errorf("missing access_token")
	}
	return &token, nil
}

func nodelocFetchUserInfo(ctx context.Context, cfg config.NodelocConnectConfig, token *nodelocTokenResponse) (email, username, subject, displayName, avatarURL string, err error) {
	auth, err := buildBearerAuthorization(token.TokenType, token.AccessToken)
	if err != nil {
		return "", "", "", "", "", err
	}
	resp, err := req.C().SetTimeout(30*time.Second).R().
		SetContext(ctx).
		SetHeader("Authorization", auth).
		SetHeader("Accept", "application/json").
		Get(cfg.UserInfoURL)
	if err != nil {
		return "", "", "", "", "", err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", "", "", "", "", fmt.Errorf("userinfo status=%d body=%s", resp.StatusCode, truncateLogValue(resp.String(), 1024))
	}
	return nodelocParseUserInfo(resp.String())
}

func nodelocParseUserInfo(body string) (email, username, subject, displayName, avatarURL string, err error) {
	json := gjson.Parse(body)
	subject = firstNonEmpty(
		json.Get("sub").String(),
		json.Get("id").String(),
		json.Get("user_id").String(),
	)
	subject = sanitizeNodelocSubject(subject)
	if subject == "" {
		return "", "", "", "", "", fmt.Errorf("missing subject")
	}

	email = strings.TrimSpace(json.Get("email").String())
	username = firstNonEmpty(
		json.Get("preferred_username").String(),
		json.Get("username").String(),
		json.Get("name").String(),
		nodelocFallbackUsername(subject),
	)
	displayName = firstNonEmpty(
		json.Get("name").String(),
		json.Get("nickname").String(),
		username,
	)
	avatarURL = firstNonEmpty(
		json.Get("picture").String(),
		json.Get("avatar_url").String(),
		json.Get("avatar").String(),
	)
	return email, username, subject, displayName, avatarURL, nil
}

func sanitizeNodelocSubject(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" || len(raw) > nodelocOAuthMaxSubjectLen {
		return ""
	}
	for _, r := range raw {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-' || r == '.' {
			continue
		}
		return ""
	}
	return raw
}

func nodelocSyntheticEmail(subject string) string {
	return "nodeloc-" + sanitizeNodelocSubject(subject) + "@nodeloc-connect.invalid"
}

func nodelocFallbackUsername(subject string) string {
	subject = sanitizeNodelocSubject(subject)
	if subject == "" {
		return "nodeloc_user"
	}
	return "nodeloc_" + strings.NewReplacer(".", "_", "-", "_").Replace(subject)
}

func nodelocSetCookie(c *gin.Context, name string, value string, secure bool) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     nodelocOAuthCookiePath,
		MaxAge:   nodelocOAuthCookieMaxAgeSec,
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
}

func nodelocClearCookie(c *gin.Context, name string, secure bool) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     name,
		Value:    "",
		Path:     nodelocOAuthCookiePath,
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
}
