package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const upstreamQuotaBodyLimit int64 = 1 << 20

type UpstreamQuotaSnapshot struct {
	Source       string   `json:"source"`
	BaseURL      string   `json:"base_url"`
	Endpoint     string   `json:"endpoint"`
	Balance      *float64 `json:"balance,omitempty"`
	Quota        *float64 `json:"quota,omitempty"`
	UsedQuota    *float64 `json:"used_quota,omitempty"`
	RequestCount *float64 `json:"request_count,omitempty"`
	Unit         string   `json:"unit,omitempty"`
	FetchedAt    string   `json:"fetched_at"`
}

func (s *AccountTestService) FetchUpstreamQuota(ctx context.Context, account *Account) (*UpstreamQuotaSnapshot, error) {
	if s == nil {
		return nil, newUpstreamModelSyncConfigError("Account test service is not configured", nil)
	}
	if account == nil {
		return nil, newUpstreamModelSyncConfigError("Account is required", nil)
	}
	if s.httpUpstream == nil {
		return nil, newUpstreamModelSyncConfigError("Upstream HTTP client is not configured", nil)
	}

	baseURL := strings.TrimSpace(account.GetCredential("base_url"))
	if baseURL == "" {
		return nil, newUpstreamModelSyncConfigError("Upstream base URL is required", nil)
	}
	apiKey := strings.TrimSpace(account.GetCredential("api_key"))
	if apiKey == "" {
		return nil, newUpstreamModelSyncConfigError("Upstream API key is required", nil)
	}
	normalizedBaseURL, err := s.validateUpstreamBaseURL(baseURL)
	if err != nil {
		return nil, newUpstreamModelSyncConfigError("Invalid upstream base URL", err)
	}

	endpoints := upstreamQuotaCandidateEndpoints(account)
	var lastErr error
	for _, endpoint := range endpoints {
		req, err := buildUpstreamQuotaRequest(ctx, normalizedBaseURL, endpoint, apiKey)
		if err != nil {
			return nil, newUpstreamModelSyncConfigError("Invalid upstream quota endpoint", err)
		}

		resp, err := s.httpUpstream.Do(req, upstreamModelsProxyURL(account), account.ID, account.Concurrency)
		if err != nil {
			lastErr = err
			continue
		}
		snapshot, err := readUpstreamQuotaResponse(resp, normalizedBaseURL, endpoint)
		if err != nil {
			lastErr = err
			continue
		}
		return snapshot, nil
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("no upstream quota endpoint configured")
	}
	return nil, newUpstreamModelSyncUpstreamError("Failed to fetch upstream quota", lastErr)
}

func upstreamQuotaCandidateEndpoints(account *Account) []string {
	if account != nil {
		if custom := strings.TrimSpace(account.GetExtraString("upstream_quota_endpoint")); custom != "" {
			return []string{custom}
		}
	}
	return []string{"/api/v1/user/profile", "/api/user/self"}
}

func buildUpstreamQuotaRequest(ctx context.Context, baseURL, endpoint, apiKey string) (*http.Request, error) {
	target, err := joinUpstreamQuotaURL(baseURL, endpoint)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)
	return req, nil
}

func joinUpstreamQuotaURL(baseURL, endpoint string) (string, error) {
	base, err := url.Parse(strings.TrimSpace(baseURL))
	if err != nil {
		return "", err
	}
	if base.Scheme == "" || base.Host == "" {
		return "", fmt.Errorf("invalid base URL")
	}
	path := strings.TrimSpace(endpoint)
	if path == "" {
		return "", fmt.Errorf("empty endpoint")
	}
	if parsed, err := url.Parse(path); err == nil && parsed.IsAbs() {
		if !strings.EqualFold(parsed.Scheme, base.Scheme) || !strings.EqualFold(parsed.Host, base.Host) {
			return "", fmt.Errorf("endpoint host must match base URL")
		}
		return parsed.String(), nil
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	if isUpstreamQuotaWellKnownEndpoint(path) {
		base.Path = path
	} else {
		base.Path = strings.TrimRight(base.Path, "/") + path
	}
	base.RawQuery = ""
	base.Fragment = ""
	return base.String(), nil
}

func isUpstreamQuotaWellKnownEndpoint(endpoint string) bool {
	switch endpoint {
	case "/api/v1/user/profile", "/api/user/self":
		return true
	default:
		return false
	}
}

func readUpstreamQuotaResponse(resp *http.Response, baseURL, endpoint string) (*UpstreamQuotaSnapshot, error) {
	if resp == nil {
		return nil, fmt.Errorf("upstream returned no response")
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, upstreamQuotaBodyLimit+1))
	if err != nil {
		return nil, fmt.Errorf("read upstream quota response: %w", err)
	}
	if int64(len(body)) > upstreamQuotaBodyLimit {
		return nil, fmt.Errorf("upstream quota response is too large")
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("upstream quota endpoint returned HTTP %d", resp.StatusCode)
	}

	var envelope map[string]any
	if err := json.Unmarshal(body, &envelope); err != nil {
		return nil, fmt.Errorf("upstream quota response was not valid JSON")
	}
	payload := unwrapUpstreamQuotaPayload(envelope)
	if len(payload) == 0 {
		return nil, fmt.Errorf("upstream quota response was empty")
	}

	snapshot := &UpstreamQuotaSnapshot{
		Source:    detectUpstreamQuotaSource(endpoint, payload),
		BaseURL:   baseURL,
		Endpoint:  endpoint,
		Balance:   firstNumber(payload, "balance", "aff_quota"),
		Quota:     firstNumber(payload, "quota", "remain_quota"),
		UsedQuota: firstNumber(payload, "used_quota", "quota_used"),
		Unit:      detectUpstreamQuotaUnit(endpoint, payload),
		FetchedAt: time.Now().UTC().Format(time.RFC3339),
	}
	snapshot.RequestCount = firstNumber(payload, "request_count")
	if snapshot.Balance == nil && snapshot.Quota == nil && snapshot.UsedQuota == nil && snapshot.RequestCount == nil {
		return nil, fmt.Errorf("upstream quota response did not include quota fields")
	}
	return snapshot, nil
}

func unwrapUpstreamQuotaPayload(raw map[string]any) map[string]any {
	if data, ok := raw["data"].(map[string]any); ok {
		return data
	}
	return raw
}

func detectUpstreamQuotaSource(endpoint string, payload map[string]any) string {
	lower := strings.ToLower(endpoint)
	if strings.Contains(lower, "/api/user/self") {
		return "newapi"
	}
	if strings.Contains(lower, "/api/v1/user/profile") {
		return "sub2api"
	}
	if _, ok := payload["used_quota"]; ok {
		return "newapi"
	}
	if _, ok := payload["balance"]; ok {
		return "sub2api"
	}
	return "custom"
}

func detectUpstreamQuotaUnit(endpoint string, payload map[string]any) string {
	if value, ok := payload["quota_unit"].(string); ok && strings.TrimSpace(value) != "" {
		return strings.TrimSpace(value)
	}
	if value, ok := payload["unit"].(string); ok && strings.TrimSpace(value) != "" {
		return strings.TrimSpace(value)
	}
	if strings.Contains(strings.ToLower(endpoint), "/api/user/self") {
		return "quota"
	}
	return "usd"
}

func firstNumber(payload map[string]any, keys ...string) *float64 {
	for _, key := range keys {
		if v, ok := parseNumberValue(payload[key]); ok {
			return &v
		}
	}
	return nil
}

func parseNumberValue(value any) (float64, bool) {
	switch v := value.(type) {
	case float64:
		return v, true
	case float32:
		return float64(v), true
	case int:
		return float64(v), true
	case int64:
		return float64(v), true
	case json.Number:
		f, err := v.Float64()
		return f, err == nil
	case string:
		f, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
		return f, err == nil
	default:
		return 0, false
	}
}
