package service

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFetchUpstreamQuotaUsesSub2APIProfileFirst(t *testing.T) {
	t.Parallel()

	upstream := &httpUpstreamRecorder{responses: []*http.Response{
		{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(`{"code":0,"message":"success","data":{"id":1,"balance":12.5}}`)),
		},
	}}
	svc := &AccountTestService{httpUpstream: upstream, cfg: upstreamModelSyncTestConfig()}

	got, err := svc.FetchUpstreamQuota(context.Background(), &Account{
		ID:       7,
		Platform: PlatformOpenAI,
		Type:     AccountTypeAPIKey,
		Credentials: map[string]any{
			"base_url": "https://sub.example.com",
			"api_key":  "sk-upstream",
		},
	})

	require.NoError(t, err)
	require.Equal(t, "sub2api", got.Source)
	require.Equal(t, "/api/v1/user/profile", got.Endpoint)
	require.NotNil(t, got.Balance)
	require.Equal(t, 12.5, *got.Balance)
	require.Equal(t, "https://sub.example.com/api/v1/user/profile", upstream.lastReq.URL.String())
	require.Equal(t, "Bearer sk-upstream", upstream.lastReq.Header.Get("Authorization"))
}

func TestFetchUpstreamQuotaUsesSiteRootForWellKnownEndpoints(t *testing.T) {
	t.Parallel()

	upstream := &httpUpstreamRecorder{resp: &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader(`{"code":0,"data":{"balance":8}}`)),
	}}
	svc := &AccountTestService{httpUpstream: upstream, cfg: upstreamModelSyncTestConfig()}

	_, err := svc.FetchUpstreamQuota(context.Background(), &Account{
		ID:       10,
		Platform: PlatformOpenAI,
		Type:     AccountTypeAPIKey,
		Credentials: map[string]any{
			"base_url": "https://sub.example.com/v1",
			"api_key":  "sk-upstream",
		},
	})

	require.NoError(t, err)
	require.Equal(t, "https://sub.example.com/api/v1/user/profile", upstream.lastReq.URL.String())
}

func TestFetchUpstreamQuotaFallsBackToNewAPIUserSelf(t *testing.T) {
	t.Parallel()

	upstream := &httpUpstreamRecorder{responses: []*http.Response{
		{
			StatusCode: http.StatusNotFound,
			Body:       io.NopCloser(strings.NewReader(`{"message":"not found"}`)),
		},
		{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(`{"success":true,"data":{"quota":100000,"used_quota":2500,"request_count":9}}`)),
		},
	}}
	svc := &AccountTestService{httpUpstream: upstream, cfg: upstreamModelSyncTestConfig()}

	got, err := svc.FetchUpstreamQuota(context.Background(), &Account{
		ID:       8,
		Platform: PlatformOpenAI,
		Type:     AccountTypeAPIKey,
		Credentials: map[string]any{
			"base_url": "https://newapi.example.com",
			"api_key":  "sk-newapi",
		},
	})

	require.NoError(t, err)
	require.Equal(t, "newapi", got.Source)
	require.Equal(t, "/api/user/self", got.Endpoint)
	require.NotNil(t, got.Quota)
	require.Equal(t, 100000.0, *got.Quota)
	require.NotNil(t, got.UsedQuota)
	require.Equal(t, 2500.0, *got.UsedQuota)
	require.Len(t, upstream.requests, 2)
	require.Equal(t, "https://newapi.example.com/api/user/self", upstream.lastReq.URL.String())
}

func TestFetchUpstreamQuotaUsesCustomEndpoint(t *testing.T) {
	t.Parallel()

	upstream := &httpUpstreamRecorder{resp: &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader(`{"balance":"3.14","unit":"usd"}`)),
	}}
	svc := &AccountTestService{httpUpstream: upstream, cfg: upstreamModelSyncTestConfig()}

	got, err := svc.FetchUpstreamQuota(context.Background(), &Account{
		ID:       9,
		Platform: PlatformOpenAI,
		Type:     AccountTypeAPIKey,
		Credentials: map[string]any{
			"base_url": "https://custom.example.com/root",
			"api_key":  "sk-custom",
		},
		Extra: map[string]any{
			"upstream_quota_endpoint": "/api/me/quota",
		},
	})

	require.NoError(t, err)
	require.Equal(t, "/api/me/quota", got.Endpoint)
	require.NotNil(t, got.Balance)
	require.Equal(t, 3.14, *got.Balance)
	require.Equal(t, "https://custom.example.com/root/api/me/quota", upstream.lastReq.URL.String())
}
