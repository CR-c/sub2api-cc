package service

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestParseOpenAIVideosRequest_CountsOfficialMultimodalContent(t *testing.T) {
	body := []byte(`{
		"model":"video-ds-2.0",
		"content":[
			{"type":"text","text":"make a video"},
			{"type":"image_url","image_url":{"url":"https://example.com/1.png"}},
			{"type":"image_url","image_url":{"url":"https://example.com/2.png"}},
			{"type":"video_url","video_url":{"url":"https://example.com/1.mp4"}},
			{"type":"audio_url","audio_url":{"url":"https://example.com/1.mp3"}}
		]
	}`)

	parsed, err := (&OpenAIGatewayService{}).ParseOpenAIVideosRequest(body)

	require.NoError(t, err)
	require.Equal(t, "video-ds-2.0", parsed.Model)
	require.Equal(t, OpenAIVideoMediaCounts{Images: 2, Videos: 1, Audios: 1}, parsed.Media)
}

func TestParseOpenAIVideosRequest_RejectsMediaOverLimit(t *testing.T) {
	tests := []struct {
		name string
		body string
		want string
	}{
		{
			name: "images",
			body: `{"model":"video-ds-2.0","content":[
				{"type":"image_url","image_url":{"url":"https://example.com/1.png"}},
				{"type":"image_url","image_url":{"url":"https://example.com/2.png"}},
				{"type":"image_url","image_url":{"url":"https://example.com/3.png"}},
				{"type":"image_url","image_url":{"url":"https://example.com/4.png"}},
				{"type":"image_url","image_url":{"url":"https://example.com/5.png"}}
			]}`,
			want: "at most 4 image",
		},
		{
			name: "videos",
			body: `{"model":"video-ds-2.0","video_urls":["https://example.com/1.mp4","https://example.com/2.mp4","https://example.com/3.mp4","https://example.com/4.mp4"]}`,
			want: "at most 3 video",
		},
		{
			name: "audios",
			body: `{"model":"video-ds-2.0","audio_urls":["https://example.com/1.mp3","https://example.com/2.mp3"]}`,
			want: "at most 1 audio",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := (&OpenAIGatewayService{}).ParseOpenAIVideosRequest([]byte(tt.body))
			require.Error(t, err)
			require.Contains(t, err.Error(), tt.want)
		})
	}
}

func TestForwardVideos_APIKeyPassthroughPreservesOfficialFields(t *testing.T) {
	gin.SetMode(gin.TestMode)

	reqBody := []byte(`{
		"model":"video-ds-2.0",
		"content":[
			{"type":"text","text":"make a video"},
			{"type":"image_url","image_url":{"url":"https://example.com/1.png"}},
			{"type":"video_url","video_url":{"url":"https://example.com/1.mp4"}},
			{"type":"audio_url","audio_url":{"url":"https://example.com/1.mp3"}}
		],
		"duration":3,
		"ratio":"16:9",
		"seed":1234
	}`)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/videos/generations", bytes.NewReader(reqBody))
	c.Request.Header.Set("Content-Type", "application/json")

	upstream := &httpUpstreamRecorder{resp: &http.Response{
		StatusCode: http.StatusOK,
		Header: http.Header{
			"Content-Type": []string{"application/json"},
			"X-Request-Id": []string{"vid-rid"},
		},
		Body: io.NopCloser(strings.NewReader(`{"id":"vid_123","status":"queued"}`)),
	}}
	svc := &OpenAIGatewayService{
		cfg:          &config.Config{},
		httpUpstream: upstream,
	}
	account := &Account{
		ID:       2424,
		Platform: PlatformOpenAI,
		Type:     AccountTypeAPIKey,
		Credentials: map[string]any{
			"api_key":  "sk-test",
			"base_url": "https://compat-upstream.example/v1",
			"model_mapping": map[string]any{
				"video-ds-2.0": "seedance-2-0-pro",
			},
		},
	}
	parsed, err := svc.ParseOpenAIVideosRequest(reqBody)
	require.NoError(t, err)

	result, err := svc.ForwardVideos(context.Background(), c, account, reqBody, parsed, "")

	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rec.Code)
	require.NotNil(t, result)
	require.Equal(t, "vid-rid", result.RequestID)
	require.Equal(t, "video-ds-2.0", result.Model)
	require.Equal(t, "seedance-2-0-pro", result.BillingModel)
	require.Equal(t, "seedance-2-0-pro", result.UpstreamModel)
	require.Equal(t, "https://compat-upstream.example/v1/videos/generations", upstream.lastReq.URL.String())
	require.Equal(t, "Bearer sk-test", upstream.lastReq.Header.Get("Authorization"))
	require.Equal(t, "seedance-2-0-pro", gjson.GetBytes(upstream.lastBody, "model").String())
	require.Equal(t, "make a video", gjson.GetBytes(upstream.lastBody, "content.0.text").String())
	require.Equal(t, "https://example.com/1.png", gjson.GetBytes(upstream.lastBody, "content.1.image_url.url").String())
	require.Equal(t, "https://example.com/1.mp4", gjson.GetBytes(upstream.lastBody, "content.2.video_url.url").String())
	require.Equal(t, "https://example.com/1.mp3", gjson.GetBytes(upstream.lastBody, "content.3.audio_url.url").String())
	require.Equal(t, int64(3), gjson.GetBytes(upstream.lastBody, "duration").Int())
	require.Equal(t, "16:9", gjson.GetBytes(upstream.lastBody, "ratio").String())
	require.Equal(t, int64(1234), gjson.GetBytes(upstream.lastBody, "seed").Int())
}

func TestForwardVideos_UsesConfiguredVideoEndpoint(t *testing.T) {
	gin.SetMode(gin.TestMode)

	reqBody := []byte(`{"model":"video-ds-2.0","prompt":"make a video"}`)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/videos/generations", bytes.NewReader(reqBody))
	c.Request.Header.Set("Content-Type", "application/json")

	upstream := &httpUpstreamRecorder{resp: &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(`{"id":"vid_123","status":"queued"}`)),
	}}
	svc := &OpenAIGatewayService{
		cfg:          &config.Config{},
		httpUpstream: upstream,
	}
	account := &Account{
		ID:       2424,
		Platform: PlatformOpenAI,
		Type:     AccountTypeAPIKey,
		Credentials: map[string]any{
			"api_key":                "sk-test",
			"base_url":               "https://compat-upstream.example",
			"openai_videos_endpoint": "/v1/video/generations",
		},
	}
	parsed, err := svc.ParseOpenAIVideosRequest(reqBody)
	require.NoError(t, err)

	_, err = svc.ForwardVideos(context.Background(), c, account, reqBody, parsed, "")

	require.NoError(t, err)
	require.NotNil(t, upstream.lastReq)
	require.Equal(t, "https://compat-upstream.example/v1/video/generations", upstream.lastReq.URL.String())
}

func TestForwardVideoTask_UsesVideosTaskEndpoint(t *testing.T) {
	gin.SetMode(gin.TestMode)

	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodGet, "/v1/videos/task_123", nil)

	upstream := &httpUpstreamRecorder{resp: &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(`{"id":"task_123","status":"in_progress","progress":45}`)),
	}}
	svc := &OpenAIGatewayService{
		cfg:          &config.Config{},
		httpUpstream: upstream,
	}
	account := &Account{
		ID:       2424,
		Platform: PlatformOpenAI,
		Type:     AccountTypeAPIKey,
		Credentials: map[string]any{
			"api_key":                "sk-test",
			"base_url":               "https://compat-upstream.example/v1",
			"openai_videos_endpoint": "/v1/videos/generations",
		},
	}

	err := svc.ForwardVideoTask(context.Background(), c, account, "task_123", false)

	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rec.Code)
	require.NotNil(t, upstream.lastReq)
	require.Equal(t, http.MethodGet, upstream.lastReq.Method)
	require.Equal(t, "https://compat-upstream.example/v1/videos/task_123", upstream.lastReq.URL.String())
	require.Equal(t, "Bearer sk-test", upstream.lastReq.Header.Get("Authorization"))
	require.JSONEq(t, `{"id":"task_123","status":"in_progress","progress":45}`, rec.Body.String())
}

func TestForwardVideoTask_ContentEndpoint(t *testing.T) {
	gin.SetMode(gin.TestMode)

	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodGet, "/v1/videos/task_123/content", nil)

	upstream := &httpUpstreamRecorder{resp: &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"video/mp4"}},
		Body:       io.NopCloser(strings.NewReader("video-bytes")),
	}}
	svc := &OpenAIGatewayService{
		cfg:          &config.Config{},
		httpUpstream: upstream,
	}
	account := &Account{
		ID:       2424,
		Platform: PlatformOpenAI,
		Type:     AccountTypeAPIKey,
		Credentials: map[string]any{
			"api_key":  "sk-test",
			"base_url": "https://compat-upstream.example",
		},
	}

	err := svc.ForwardVideoTask(context.Background(), c, account, "task_123", true)

	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rec.Code)
	require.NotNil(t, upstream.lastReq)
	require.Equal(t, "https://compat-upstream.example/v1/videos/task_123/content", upstream.lastReq.URL.String())
	require.Equal(t, "video/mp4", rec.Header().Get("Content-Type"))
	require.Equal(t, "video-bytes", rec.Body.String())
}

func TestForwardVideoTask_ContentEndpointProxiesJSONVideoURL(t *testing.T) {
	gin.SetMode(gin.TestMode)

	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodGet, "/v1/videos/task_123/content", nil)

	upstream := &httpUpstreamRecorder{responses: []*http.Response{
		{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body: io.NopCloser(strings.NewReader(`{
				"id":"task_123",
				"status":"completed",
				"result":{"resultUrls":["https://cdn.example/video.mp4"]}
			}`)),
		},
		{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"video/mp4"}},
			Body:       io.NopCloser(strings.NewReader("video-bytes")),
		},
	}}
	svc := &OpenAIGatewayService{
		cfg:          &config.Config{},
		httpUpstream: upstream,
	}
	account := &Account{
		ID:       2424,
		Platform: PlatformOpenAI,
		Type:     AccountTypeAPIKey,
		Credentials: map[string]any{
			"api_key":  "sk-test",
			"base_url": "https://compat-upstream.example",
		},
	}

	err := svc.ForwardVideoTask(context.Background(), c, account, "task_123", true)

	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Len(t, upstream.requests, 2)
	require.Equal(t, "https://compat-upstream.example/v1/videos/task_123/content", upstream.requests[0].URL.String())
	require.Equal(t, "https://cdn.example/video.mp4", upstream.requests[1].URL.String())
	require.Equal(t, "video/mp4", rec.Header().Get("Content-Type"))
	require.Equal(t, "video-bytes", rec.Body.String())
}

func TestForwardVideoTask_ContentEndpointProxiesNestedJimengVideoURL(t *testing.T) {
	gin.SetMode(gin.TestMode)

	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodGet, "/v1/videos/task_123/content", nil)

	upstream := &httpUpstreamRecorder{responses: []*http.Response{
		{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body: io.NopCloser(strings.NewReader(`{
				"id":"task_123",
				"status":"completed",
				"result":{
					"output":{"outputUrls":["https://cdn.example/nested-video.mp4"]},
					"outputs":["https://cdn.example/output-video.mp4"],
					"videoUrl":"https://cdn.example/camel-video.mp4",
					"videoUrls":["https://cdn.example/list-video.mp4"]
				}
			}`)),
		},
		{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"video/mp4"}},
			Body:       io.NopCloser(strings.NewReader("video-bytes")),
		},
	}}
	svc := &OpenAIGatewayService{
		cfg:          &config.Config{},
		httpUpstream: upstream,
	}
	account := &Account{
		ID:       2424,
		Platform: PlatformOpenAI,
		Type:     AccountTypeAPIKey,
		Credentials: map[string]any{
			"api_key":  "sk-test",
			"base_url": "https://compat-upstream.example",
		},
	}

	err := svc.ForwardVideoTask(context.Background(), c, account, "task_123", true)

	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Len(t, upstream.requests, 2)
	require.Equal(t, "https://compat-upstream.example/v1/videos/task_123/content", upstream.requests[0].URL.String())
	require.Equal(t, "https://cdn.example/nested-video.mp4", upstream.requests[1].URL.String())
	require.Equal(t, "video/mp4", rec.Header().Get("Content-Type"))
	require.Equal(t, "video-bytes", rec.Body.String())
}

func TestForwardVideoTask_NormalizesSingularConfiguredVideoEndpoint(t *testing.T) {
	gin.SetMode(gin.TestMode)

	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodGet, "/v1/videos/task_123", nil)

	upstream := &httpUpstreamRecorder{resp: &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(`{"id":"task_123","status":"queued"}`)),
	}}
	svc := &OpenAIGatewayService{
		cfg:          &config.Config{},
		httpUpstream: upstream,
	}
	account := &Account{
		ID:       2424,
		Platform: PlatformOpenAI,
		Type:     AccountTypeAPIKey,
		Credentials: map[string]any{
			"api_key":                "sk-test",
			"base_url":               "https://compat-upstream.example",
			"openai_videos_endpoint": "/v1/video/generations",
		},
	}

	err := svc.ForwardVideoTask(context.Background(), c, account, "task_123", false)

	require.NoError(t, err)
	require.NotNil(t, upstream.lastReq)
	require.Equal(t, "https://compat-upstream.example/v1/videos/task_123", upstream.lastReq.URL.String())
}
