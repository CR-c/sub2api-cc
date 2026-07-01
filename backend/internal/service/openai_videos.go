package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/Wei-Shaw/sub2api/internal/util/responseheaders"
	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
	"go.uber.org/zap"
)

const (
	maxOpenAIVideoInputImages = 4
	maxOpenAIVideoInputVideos = 3
	maxOpenAIVideoInputAudios = 1
)

type OpenAIVideosRequest struct {
	Model    string
	Media    OpenAIVideoMediaCounts
	Body     []byte
	bodyHash string
}

type OpenAIVideoMediaCounts struct {
	Images int
	Videos int
	Audios int
}

func (s *OpenAIGatewayService) ParseOpenAIVideosRequest(body []byte) (*OpenAIVideosRequest, error) {
	if len(body) == 0 {
		return nil, fmt.Errorf("request body is empty")
	}
	if !gjson.ValidBytes(body) {
		return nil, fmt.Errorf("failed to parse request body")
	}
	model := strings.TrimSpace(gjson.GetBytes(body, "model").String())
	if model == "" {
		return nil, fmt.Errorf("model is required")
	}
	counts := CountOpenAIVideoMediaInputs(body)
	if counts.Images > maxOpenAIVideoInputImages {
		return nil, fmt.Errorf("video generation supports at most %d image inputs", maxOpenAIVideoInputImages)
	}
	if counts.Videos > maxOpenAIVideoInputVideos {
		return nil, fmt.Errorf("video generation supports at most %d video inputs", maxOpenAIVideoInputVideos)
	}
	if counts.Audios > maxOpenAIVideoInputAudios {
		return nil, fmt.Errorf("video generation supports at most %d audio input", maxOpenAIVideoInputAudios)
	}
	return &OpenAIVideosRequest{
		Model: model,
		Media: counts,
		Body:  body,
	}, nil
}

func CountOpenAIVideoMediaInputs(body []byte) OpenAIVideoMediaCounts {
	counts := OpenAIVideoMediaCounts{}
	countContentMedia(gjson.GetBytes(body, "content"), &counts)
	countContentMedia(gjson.GetBytes(body, "input"), &counts)

	counts.Images += countAnyMediaArray(gjson.GetBytes(body, "image_urls"))
	counts.Images += countAnyMediaArray(gjson.GetBytes(body, "images"))
	counts.Images += countAnyMediaArray(gjson.GetBytes(body, "reference_images"))
	counts.Videos += countAnyMediaArray(gjson.GetBytes(body, "video_urls"))
	counts.Videos += countAnyMediaArray(gjson.GetBytes(body, "videos"))
	counts.Audios += countAnyMediaArray(gjson.GetBytes(body, "audio_urls"))
	counts.Audios += countAnyMediaArray(gjson.GetBytes(body, "audios"))
	if strings.TrimSpace(gjson.GetBytes(body, "audio_url").String()) != "" {
		counts.Audios++
	}
	return counts
}

func countContentMedia(value gjson.Result, counts *OpenAIVideoMediaCounts) {
	if counts == nil || !value.Exists() {
		return
	}
	if value.IsArray() {
		value.ForEach(func(_, item gjson.Result) bool {
			countContentMediaItem(item, counts)
			return true
		})
		return
	}
	countContentMediaItem(value, counts)
}

func countContentMediaItem(item gjson.Result, counts *OpenAIVideoMediaCounts) {
	if !item.IsObject() {
		return
	}
	imageCounted := false
	videoCounted := false
	audioCounted := false
	switch strings.ToLower(strings.TrimSpace(item.Get("type").String())) {
	case "image_url", "input_image", "image":
		counts.Images++
		imageCounted = true
	case "video_url", "input_video", "video":
		counts.Videos++
		videoCounted = true
	case "audio_url", "input_audio", "audio":
		counts.Audios++
		audioCounted = true
	}
	if !imageCounted && item.Get("image_url").Exists() {
		counts.Images++
	}
	if !videoCounted && item.Get("video_url").Exists() {
		counts.Videos++
	}
	if !audioCounted && item.Get("audio_url").Exists() {
		counts.Audios++
	}
}

func countAnyMediaArray(value gjson.Result) int {
	if !value.Exists() {
		return 0
	}
	if value.IsArray() {
		return int(value.Get("#").Int())
	}
	if strings.TrimSpace(value.String()) != "" {
		return 1
	}
	return 0
}

func (s *OpenAIGatewayService) ForwardVideos(
	ctx context.Context,
	c *gin.Context,
	account *Account,
	body []byte,
	parsed *OpenAIVideosRequest,
	defaultMappedModel string,
) (*OpenAIForwardResult, error) {
	startTime := time.Now()
	if parsed == nil {
		return nil, fmt.Errorf("parsed videos request is required")
	}

	originalModel := strings.TrimSpace(parsed.Model)
	if originalModel == "" {
		writeOpenAIVideosError(c, http.StatusBadRequest, "invalid_request_error", "model is required")
		return nil, fmt.Errorf("missing model in request")
	}

	billingModel := resolveOpenAIForwardModel(account, originalModel, defaultMappedModel)
	upstreamModel := normalizeOpenAIModelForUpstream(account, billingModel)
	upstreamBody := body
	if upstreamModel != originalModel {
		upstreamBody = ReplaceModelInBody(body, upstreamModel)
	}

	logger.L().Debug("openai videos: forwarding",
		zap.Int64("account_id", account.ID),
		zap.String("original_model", originalModel),
		zap.String("billing_model", billingModel),
		zap.String("upstream_model", upstreamModel),
	)

	apiKey := account.GetOpenAIApiKey()
	if apiKey == "" {
		return nil, fmt.Errorf("account %d missing api_key", account.ID)
	}
	baseURL := account.GetOpenAIBaseURL()
	if baseURL == "" {
		baseURL = "https://api.openai.com"
	}
	validatedURL, err := s.validateUpstreamBaseURL(baseURL)
	if err != nil {
		return nil, fmt.Errorf("invalid base_url: %w", err)
	}
	targetURL := buildOpenAIVideosURLForAccount(validatedURL, account)

	upstreamCtx, releaseUpstreamCtx := detachUpstreamContext(ctx)
	upstreamReq, err := http.NewRequestWithContext(upstreamCtx, http.MethodPost, targetURL, bytes.NewReader(upstreamBody))
	releaseUpstreamCtx()
	if err != nil {
		return nil, fmt.Errorf("build upstream request: %w", err)
	}
	upstreamReq = upstreamReq.WithContext(WithHTTPUpstreamProfile(upstreamReq.Context(), HTTPUpstreamProfileOpenAI))
	upstreamReq.Header.Set("Content-Type", "application/json")
	upstreamReq.Header.Set("Authorization", "Bearer "+apiKey)
	upstreamReq.Header.Set("Accept", "application/json")
	for key, values := range c.Request.Header {
		if !openaiCCRawAllowedHeaders[strings.ToLower(key)] {
			continue
		}
		for _, value := range values {
			upstreamReq.Header.Add(key, value)
		}
	}
	if customUA := account.GetOpenAIUserAgent(); customUA != "" {
		upstreamReq.Header.Set("user-agent", customUA)
	}

	proxyURL := ""
	if account.Proxy != nil {
		proxyURL = account.Proxy.URL()
	}
	resp, err := s.httpUpstream.Do(upstreamReq, proxyURL, account.ID, account.Concurrency)
	if err != nil {
		safeErr := sanitizeUpstreamErrorMessage(err.Error())
		setOpsUpstreamError(c, 0, safeErr, "")
		appendOpsUpstreamError(c, OpsUpstreamErrorEvent{
			Platform:           account.Platform,
			AccountID:          account.ID,
			AccountName:        account.Name,
			UpstreamStatusCode: 0,
			Kind:               "request_error",
			Message:            safeErr,
		})
		writeOpenAIVideosError(c, http.StatusBadGateway, "upstream_error", "Upstream request failed")
		return nil, fmt.Errorf("upstream request failed: %s", safeErr)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode >= 400 {
		respBody := s.readUpstreamErrorBody(resp)
		_ = resp.Body.Close()
		resp.Body = io.NopCloser(bytes.NewReader(respBody))
		upstreamMsg := sanitizeUpstreamErrorMessage(strings.TrimSpace(extractUpstreamErrorMessage(respBody)))
		if s.shouldFailoverOpenAIUpstreamResponse(resp.StatusCode, upstreamMsg, respBody) {
			appendOpsUpstreamError(c, OpsUpstreamErrorEvent{
				Platform:           account.Platform,
				AccountID:          account.ID,
				AccountName:        account.Name,
				UpstreamStatusCode: resp.StatusCode,
				UpstreamRequestID:  resp.Header.Get("x-request-id"),
				Kind:               "failover",
				Message:            upstreamMsg,
			})
			s.handleOpenAIAccountUpstreamError(ctx, account, resp.StatusCode, resp.Header, respBody, upstreamModel)
			return nil, &UpstreamFailoverError{
				StatusCode:             resp.StatusCode,
				ResponseBody:           respBody,
				RetryableOnSameAccount: account.IsPoolMode() && account.IsPoolModeRetryableStatus(resp.StatusCode),
			}
		}
		writeOpenAIVideosUpstreamResponse(c, resp, respBody, s.responseHeaderFilter)
		return nil, fmt.Errorf("upstream returned status %d", resp.StatusCode)
	}

	respBody, err := ReadUpstreamResponseBody(resp.Body, s.cfg, c, openAITooLargeError)
	if err != nil {
		if !errors.Is(err, ErrUpstreamResponseBodyTooLarge) {
			writeOpenAIVideosError(c, http.StatusBadGateway, "api_error", "Failed to read upstream response")
		}
		return nil, fmt.Errorf("read upstream body: %w", err)
	}
	writeOpenAIVideosUpstreamResponse(c, resp, respBody, s.responseHeaderFilter)

	return &OpenAIForwardResult{
		RequestID:       firstNonEmptyString(resp.Header.Get("x-request-id"), resp.Header.Get("request-id")),
		Model:           originalModel,
		BillingModel:    billingModel,
		UpstreamModel:   upstreamModel,
		Stream:          false,
		ResponseHeaders: resp.Header.Clone(),
		Duration:        time.Since(startTime),
	}, nil
}

func writeOpenAIVideosUpstreamResponse(c *gin.Context, resp *http.Response, body []byte, filter *responseheaders.CompiledHeaderFilter) {
	if c == nil || resp == nil || c.Writer.Written() {
		return
	}
	if resp.Header != nil {
		responseheaders.WriteFilteredHeaders(c.Writer.Header(), resp.Header, filter)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "" {
		c.Writer.Header().Set("Content-Type", ct)
	} else {
		c.Writer.Header().Set("Content-Type", "application/json")
	}
	c.Writer.WriteHeader(resp.StatusCode)
	_, _ = c.Writer.Write(body)
}

func writeOpenAIVideosError(c *gin.Context, statusCode int, errType, message string) {
	c.JSON(statusCode, gin.H{
		"error": gin.H{
			"type":    errType,
			"message": message,
		},
	})
}

func buildOpenAIVideosURL(base string) string {
	return buildOpenAIEndpointURL(base, openAIVideosGenerationsEndpoint)
}

func buildOpenAIVideosURLForAccount(base string, account *Account) string {
	endpoint := openAIVideosGenerationsEndpoint
	if customEndpoint := account.GetOpenAIVideosEndpoint(); customEndpoint != "" {
		endpoint = customEndpoint
	}
	return buildOpenAIEndpointURL(base, endpoint)
}

func (s *OpenAIGatewayService) ForwardVideoTask(
	ctx context.Context,
	c *gin.Context,
	account *Account,
	taskID string,
	content bool,
) error {
	taskID = strings.TrimSpace(taskID)
	if taskID == "" {
		writeOpenAIVideosError(c, http.StatusBadRequest, "invalid_request_error", "task id is required")
		return fmt.Errorf("task id is required")
	}
	if account == nil {
		writeOpenAIVideosError(c, http.StatusBadGateway, "api_error", "account is required")
		return fmt.Errorf("account is required")
	}
	apiKey := account.GetOpenAIApiKey()
	if apiKey == "" {
		return fmt.Errorf("account %d missing api_key", account.ID)
	}
	baseURL := account.GetOpenAIBaseURL()
	if baseURL == "" {
		baseURL = "https://api.openai.com"
	}
	validatedURL, err := s.validateUpstreamBaseURL(baseURL)
	if err != nil {
		return fmt.Errorf("invalid base_url: %w", err)
	}

	targetURL := buildOpenAIVideoTaskURLForAccount(validatedURL, account, taskID, content)
	upstreamCtx, releaseUpstreamCtx := detachUpstreamContext(ctx)
	upstreamReq, err := http.NewRequestWithContext(upstreamCtx, http.MethodGet, targetURL, nil)
	releaseUpstreamCtx()
	if err != nil {
		return fmt.Errorf("build upstream request: %w", err)
	}
	upstreamReq = upstreamReq.WithContext(WithHTTPUpstreamProfile(upstreamReq.Context(), HTTPUpstreamProfileOpenAI))
	upstreamReq.Header.Set("Authorization", "Bearer "+apiKey)
	if content {
		upstreamReq.Header.Set("Accept", "video/*,application/octet-stream,*/*")
	} else {
		upstreamReq.Header.Set("Accept", "application/json")
	}
	if customUA := account.GetOpenAIUserAgent(); customUA != "" {
		upstreamReq.Header.Set("user-agent", customUA)
	}

	proxyURL := ""
	if account.Proxy != nil {
		proxyURL = account.Proxy.URL()
	}
	resp, err := s.httpUpstream.Do(upstreamReq, proxyURL, account.ID, account.Concurrency)
	if err != nil {
		safeErr := sanitizeUpstreamErrorMessage(err.Error())
		writeOpenAIVideosError(c, http.StatusBadGateway, "upstream_error", "Upstream request failed")
		return fmt.Errorf("upstream request failed: %s", safeErr)
	}
	defer func() { _ = resp.Body.Close() }()

	respBody, err := ReadUpstreamResponseBody(resp.Body, s.cfg, c, openAITooLargeError)
	if err != nil {
		if !errors.Is(err, ErrUpstreamResponseBodyTooLarge) {
			writeOpenAIVideosError(c, http.StatusBadGateway, "api_error", "Failed to read upstream response")
		}
		return fmt.Errorf("read upstream body: %w", err)
	}
	if content && resp.StatusCode >= 200 && resp.StatusCode < 300 && isJSONContentType(resp.Header.Get("Content-Type")) {
		if videoURL := extractOpenAIVideoContentURL(respBody); videoURL != "" {
			return s.proxyOpenAIVideoContentURL(ctx, c, account, videoURL)
		}
	}
	writeOpenAIVideosUpstreamResponse(c, resp, respBody, s.responseHeaderFilter)
	return nil
}

func isJSONContentType(contentType string) bool {
	return strings.Contains(strings.ToLower(contentType), "application/json")
}

func extractOpenAIVideoContentURL(body []byte) string {
	if !gjson.ValidBytes(body) {
		return ""
	}
	paths := []string{
		"result.output.outputUrls.0",
		"result.output.videoUrls.0",
		"result.output.outputs.0",
		"result.output.resultUrls.0",
		"result.output.videoUrl",
		"result.output.video_url",
		"result.output.url",
		"video_url",
		"videoUrl",
		"content_url",
		"output_url",
		"result_url",
		"videoUrls.0",
		"outputs.0",
		"resultUrls.0",
		"outputUrls.0",
		"result.video_url",
		"result.videoUrl",
		"result.content_url",
		"result.output_url",
		"result.result_url",
		"result.videoUrls.0",
		"result.outputs.0",
		"result.resultUrls.0",
		"result.outputUrls.0",
		"data.video_url",
		"data.videoUrl",
		"data.content_url",
		"data.output_url",
		"data.result_url",
		"data.videoUrls.0",
		"data.outputs.0",
		"data.resultUrls.0",
		"data.outputUrls.0",
		"data.result.output.outputUrls.0",
		"data.result.output.videoUrls.0",
		"data.result.output.outputs.0",
		"data.result.output.resultUrls.0",
		"data.result.output.videoUrl",
		"data.result.output.video_url",
		"data.result.output.url",
		"data.result.video_url",
		"data.result.videoUrl",
		"data.result.videoUrls.0",
		"data.result.outputs.0",
		"data.result.resultUrls.0",
		"data.result.outputUrls.0",
	}
	for _, path := range paths {
		if candidate := strings.TrimSpace(gjson.GetBytes(body, path).String()); isHTTPURL(candidate) {
			return candidate
		}
	}
	return ""
}

func isHTTPURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	return u.Scheme == "http" || u.Scheme == "https"
}

func (s *OpenAIGatewayService) proxyOpenAIVideoContentURL(ctx context.Context, c *gin.Context, account *Account, videoURL string) error {
	upstreamCtx, releaseUpstreamCtx := detachUpstreamContext(ctx)
	req, err := http.NewRequestWithContext(upstreamCtx, http.MethodGet, videoURL, nil)
	releaseUpstreamCtx()
	if err != nil {
		return fmt.Errorf("build video content request: %w", err)
	}
	req = req.WithContext(WithHTTPUpstreamProfile(req.Context(), HTTPUpstreamProfileOpenAI))
	req.Header.Set("Accept", "video/*,application/octet-stream,*/*")
	if rangeHeader := c.Request.Header.Get("Range"); rangeHeader != "" {
		req.Header.Set("Range", rangeHeader)
	}
	if customUA := account.GetOpenAIUserAgent(); customUA != "" {
		req.Header.Set("user-agent", customUA)
	}

	proxyURL := ""
	if account.Proxy != nil {
		proxyURL = account.Proxy.URL()
	}
	resp, err := s.httpUpstream.Do(req, proxyURL, account.ID, account.Concurrency)
	if err != nil {
		safeErr := sanitizeUpstreamErrorMessage(err.Error())
		writeOpenAIVideosError(c, http.StatusBadGateway, "upstream_error", "Upstream video content request failed")
		return fmt.Errorf("upstream video content request failed: %s", safeErr)
	}
	defer func() { _ = resp.Body.Close() }()

	respBody, err := ReadUpstreamResponseBody(resp.Body, s.cfg, c, openAITooLargeError)
	if err != nil {
		if !errors.Is(err, ErrUpstreamResponseBodyTooLarge) {
			writeOpenAIVideosError(c, http.StatusBadGateway, "api_error", "Failed to read upstream video content")
		}
		return fmt.Errorf("read upstream video content: %w", err)
	}
	writeOpenAIVideosUpstreamResponse(c, resp, respBody, s.responseHeaderFilter)
	return nil
}

func buildOpenAIVideoTaskURLForAccount(base string, account *Account, taskID string, content bool) string {
	endpoint := strings.TrimSuffix(strings.TrimSpace(openAIVideosGenerationsEndpoint), "/")
	if customEndpoint := account.GetOpenAIVideosEndpoint(); customEndpoint != "" {
		endpoint = strings.TrimSuffix(strings.TrimSpace(customEndpoint), "/")
	}
	endpoint = strings.Replace(endpoint, "/video/", "/videos/", 1)
	if strings.HasSuffix(endpoint, "/generations") {
		endpoint = strings.TrimSuffix(endpoint, "/generations")
	}
	endpoint = endpoint + "/" + taskID
	if content {
		endpoint += "/content"
	}
	return buildOpenAIEndpointURL(base, endpoint)
}
