package admin

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/tlsfingerprint"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type upstreamQuotaHTTPStub struct {
	lastReq *http.Request
	resp    *http.Response
}

func (s *upstreamQuotaHTTPStub) Do(req *http.Request, _ string, _ int64, _ int) (*http.Response, error) {
	s.lastReq = req
	return s.resp, nil
}

func (s *upstreamQuotaHTTPStub) DoWithTLS(req *http.Request, proxyURL string, accountID int64, accountConcurrency int, _ *tlsfingerprint.Profile) (*http.Response, error) {
	return s.Do(req, proxyURL, accountID, accountConcurrency)
}

func TestAccountHandlerGetUpstreamQuota(t *testing.T) {
	gin.SetMode(gin.TestMode)

	adminSvc := newStubAdminService()
	adminSvc.accounts = []service.Account{{
		ID:       42,
		Name:     "upstream-account",
		Platform: service.PlatformOpenAI,
		Type:     service.AccountTypeAPIKey,
		Status:   service.StatusActive,
		Credentials: map[string]any{
			"base_url": "https://upstream.example.com/v1",
			"api_key":  "sk-secret",
		},
	}}
	upstream := &upstreamQuotaHTTPStub{resp: &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(bytes.NewBufferString(`{"code":0,"data":{"balance":6.25}}`)),
	}}
	testSvc := service.NewAccountTestService(
		nil, nil, nil, nil, upstream,
		&config.Config{Security: config.SecurityConfig{URLAllowlist: config.URLAllowlistConfig{Enabled: false}}},
		nil,
	)
	handler := NewAccountHandler(adminSvc, nil, nil, nil, nil, nil, nil, testSvc, nil, nil, nil, nil, nil)

	router := gin.New()
	router.GET("/api/v1/admin/accounts/:id/upstream-quota", handler.GetUpstreamQuota)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/accounts/42/upstream-quota", nil)
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "https://upstream.example.com/api/v1/user/profile", upstream.lastReq.URL.String())
	require.Equal(t, "Bearer sk-secret", upstream.lastReq.Header.Get("Authorization"))
	require.Contains(t, rec.Body.String(), `"balance":6.25`)
	require.NotContains(t, rec.Body.String(), "sk-secret")
}
