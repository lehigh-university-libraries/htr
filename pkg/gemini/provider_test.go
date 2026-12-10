package gemini

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/lehigh-university-libraries/htr/pkg/providers"
)

var _ providers.Client = (*Client)(nil)

func TestErrorOutputShowsMessageAndRedactsCredential(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":{"message":"Invalid schema; key secret-key\nmore detail"}}`))
	}))
	defer server.Close()
	var output bytes.Buffer
	client, err := NewClient(Options{Endpoint: server.URL, APIKey: staticKey("secret-key"), ErrorOutput: &output})
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Extract(context.Background(), testRequest([]byte("image")))
	if err == nil || strings.Contains(err.Error(), "Invalid schema") {
		t.Fatalf("provider error lost redaction: %v", err)
	}
	if got := output.String(); got != "Gemini error: Invalid schema; key [REDACTED] more detail\n" {
		t.Fatalf("diagnostic = %q", got)
	}
}

func TestStructuredResponseSchema(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		var body generateRequest
		if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body.GenerationConfig.ResponseMIMEType != "application/json" || string(body.GenerationConfig.ResponseJSONSchema) != `{"type":"object"}` {
			t.Fatalf("schema not sent: %+v", body.GenerationConfig)
		}
		_, _ = w.Write([]byte(`{"candidates":[{"finishReason":"STOP","content":{"parts":[{"text":"{}"}]}}]}`))
	}))
	defer server.Close()
	client, err := NewClient(Options{Endpoint: server.URL, APIKey: staticKey("key"), ResponseJSONSchema: json.RawMessage(`{"type":"object"}`)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Extract(context.Background(), testRequest([]byte("image"))); err != nil {
		t.Fatal(err)
	}
	if _, err := NewClient(Options{APIKey: staticKey("key"), ResponseJSONSchema: json.RawMessage(`{`)}); err == nil {
		t.Fatal("invalid schema accepted")
	}
}

func TestClientExtractUsesHeaderCredentialAndIgnoresThoughts(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/models/gemini-2.5-pro:generateContent" || request.URL.RawQuery != "" {
			t.Errorf("unexpected request URL: %s", request.URL.String())
		}
		if got := request.Header.Get("x-goog-api-key"); got != "gemini-key" {
			t.Errorf("API key header = %q", got)
		}
		var body generateRequest
		if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if len(body.Contents) != 1 || len(body.Contents[0].Parts) != 2 || body.Contents[0].Parts[0].Text != "Transcribe café" {
			t.Fatalf("unexpected request: %#v", body)
		}
		_, _ = w.Write([]byte(`{"modelVersion":"gemini-2.5-pro-002","candidates":[{"finishReason":"STOP","content":{"parts":[{"text":"private reasoning","thought":true},{"text":"Here's the text from the image: café 世界"}]}}],"usageMetadata":{"promptTokenCount":8,"candidatesTokenCount":3}}`))
	}))
	defer server.Close()
	client, err := NewClient(Options{Endpoint: server.URL, APIKey: staticKey("gemini-key"), IncludeThoughts: true})
	if err != nil {
		t.Fatal(err)
	}
	result, err := client.Extract(context.Background(), testRequest([]byte("image")))
	if err != nil {
		t.Fatal(err)
	}
	if result.Text != "café 世界" || result.Usage.InputTokens != 8 || result.Usage.OutputTokens != 3 || result.EffectiveModel != "gemini-2.5-pro-002" {
		t.Fatalf("unexpected result: %#v", result)
	}
}

func TestClientResolutionFallback(t *testing.T) {
	t.Parallel()
	var mu sync.Mutex
	var resolutions []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		var body generateRequest
		if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		mu.Lock()
		resolutions = append(resolutions, body.GenerationConfig.MediaResolution)
		attempt := len(resolutions)
		mu.Unlock()
		if attempt == 1 {
			_, _ = w.Write([]byte(`{"candidates":[{"finishReason":"MAX_TOKENS","content":{"parts":[{"text":"partial"}]}}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"candidates":[{"finishReason":"STOP","content":{"parts":[{"text":"complete"}]}}]}`))
	}))
	defer server.Close()
	client, err := NewClient(Options{
		Endpoint: server.URL, APIKey: staticKey("key"),
		MediaResolution: "MEDIA_RESOLUTION_HIGH", MediaResolutionFallback: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	result, err := client.Extract(context.Background(), testRequest([]byte("image")))
	if err != nil || result.Text != "complete" {
		t.Fatalf("result = %#v, error = %v", result, err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(resolutions) != 2 || resolutions[0] != "MEDIA_RESOLUTION_HIGH" || resolutions[1] != "MEDIA_RESOLUTION_MEDIUM" {
		t.Fatalf("resolution attempts = %#v", resolutions)
	}
}

func TestClientErrorsAreRedactedAndRedirectSafe(t *testing.T) {
	t.Parallel()
	secret := "sensitive-upstream-response"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(secret))
	}))
	defer server.Close()
	client, err := NewClient(Options{Endpoint: server.URL, APIKey: staticKey("private-key")})
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Extract(context.Background(), testRequest([]byte("image")))
	var providerError *providers.Error
	if !errors.As(err, &providerError) || providerError.Kind != providers.ErrorAuthentication {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Contains(err.Error(), secret) || strings.Contains(err.Error(), "private-key") || strings.Contains(err.Error(), server.URL) {
		t.Fatalf("error leaked sensitive data: %q", err)
	}

	var destinationCalls atomic.Int32
	destination := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { destinationCalls.Add(1) }))
	defer destination.Close()
	redirect := httptest.NewServer(http.RedirectHandler(destination.URL, http.StatusTemporaryRedirect))
	defer redirect.Close()
	redirectClient, err := NewClient(Options{Endpoint: redirect.URL, APIKey: staticKey("private-key")})
	if err != nil {
		t.Fatal(err)
	}
	_, err = redirectClient.Extract(context.Background(), testRequest([]byte("image")))
	if !errors.As(err, &providerError) || providerError.Kind != providers.ErrorTransport || destinationCalls.Load() != 0 {
		t.Fatalf("redirect was not safely blocked: error=%v calls=%d", err, destinationCalls.Load())
	}
}

func TestNewClientRejectsInvalidResolution(t *testing.T) {
	t.Parallel()
	if _, err := NewClient(Options{APIKey: staticKey("key"), MediaResolution: "arbitrary"}); err == nil {
		t.Fatal("expected invalid resolution error")
	}
}

func TestLegacyProviderValidation(t *testing.T) {
	provider := New()
	if provider.Name() != "gemini" {
		t.Fatalf("Name() = %q", provider.Name())
	}
	t.Setenv("GEMINI_API_KEY", "")
	if err := provider.ValidateConfig(providers.Config{}); err == nil {
		t.Fatal("expected missing key error")
	}
	t.Setenv("GEMINI_API_KEY", "key")
	if err := provider.ValidateConfig(providers.Config{}); err != nil {
		t.Fatal(err)
	}
}

func testRequest(image []byte) providers.Request {
	return providers.Request{
		Model:       "gemini-2.5-pro",
		Prompt:      "Transcribe café",
		Temperature: 0.2,
		Image:       providers.Image{Data: image, MediaType: "image/png", Filename: "page.png"},
	}
}

func staticKey(value string) CredentialSource {
	return func(context.Context) (string, error) { return value, nil }
}

func TestThinkingSpendControls(t *testing.T) {
	for _, level := range []string{"minimal", "low", "medium", "high"} {
		t.Run(level, func(t *testing.T) {
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				var body map[string]json.RawMessage
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Fatal(err)
				}
				var config map[string]json.RawMessage
				if err := json.Unmarshal(body["generationConfig"], &config); err != nil {
					t.Fatal(err)
				}
				if _, ok := config["temperature"]; ok {
					t.Error("temperature must be omitted")
				}
				if string(config["maxOutputTokens"]) != "1024" {
					t.Error("missing token limit")
				}
				var thinking thinkingConfig
				if err := json.Unmarshal(config["thinkingConfig"], &thinking); err != nil || thinking.ThinkingLevel != strings.ToUpper(level) {
					t.Errorf("thinking = %#v, err=%v", thinking, err)
				}
				_, _ = w.Write([]byte(`{"candidates":[{"finishReason":"MAX_TOKENS","content":{"parts":[{"text":"partial"}]}}],"usageMetadata":{"promptTokenCount":8,"candidatesTokenCount":3,"thoughtsTokenCount":1021}}`))
			}))
			defer server.Close()
			c, err := NewClient(Options{Endpoint: server.URL, APIKey: staticKey("key"), ThinkingLevel: level, MaxOutputTokens: 1024, OmitTemperature: true})
			if err != nil {
				t.Fatal(err)
			}
			result, err := c.Extract(context.Background(), testRequest([]byte("image")))
			var providerError *providers.Error
			if !errors.As(err, &providerError) || providerError.Kind != providers.ErrorOutputLimit || calls != 1 || result.Usage.ThoughtTokens != 1021 || result.Usage.OutputTokens != 3 {
				t.Fatalf("result=%#v err=%v calls=%d", result, err, calls)
			}
		})
	}
	if _, err := NewClient(Options{APIKey: staticKey("key"), ThinkingLevel: "invalid"}); err == nil {
		t.Fatal("invalid level accepted")
	}
	if _, err := NewClient(Options{APIKey: staticKey("key"), MaxOutputTokens: -1}); err == nil {
		t.Fatal("negative limit accepted")
	}
}

func TestGemini4Requests(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name          string
		model         string
		thinkingLevel string
		wantCalls     int32
		wantErr       providers.ErrorKind
	}{
		{name: "argon omits temperature", model: "gemini-4-argon", thinkingLevel: "high", wantCalls: 1},
		{name: "cyber permissive variant", model: "gemini-4-argon-cyber-permissive", thinkingLevel: "low", wantCalls: 1},
		{name: "minimal rejected locally", model: "gemini-4-argon", thinkingLevel: "minimal", wantErr: providers.ErrorInvalidRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				if r.URL.Path != "/models/"+tt.model+":generateContent" {
					t.Errorf("path = %s", r.URL.Path)
				}
				var body struct {
					GenerationConfig map[string]json.RawMessage `json:"generationConfig"`
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Fatal(err)
				}
				if _, ok := body.GenerationConfig["temperature"]; ok {
					t.Error("Gemini 4 requests must omit temperature")
				}
				if got, want := string(body.GenerationConfig["thinkingConfig"]), `{"thinkingLevel":"`+strings.ToUpper(tt.thinkingLevel)+`"}`; got != want {
					t.Errorf("thinkingConfig = %s, want %s", got, want)
				}
				_, _ = w.Write([]byte(`{"modelVersion":"` + tt.model + `","candidates":[{"finishReason":"STOP","content":{"parts":[{"text":"<a>","thought":false},{"text":"x</a>"}]}}]}`))
			}))
			defer server.Close()
			client, err := NewClient(Options{Endpoint: server.URL, APIKey: staticKey("key"), ThinkingLevel: tt.thinkingLevel})
			if err != nil {
				t.Fatal(err)
			}
			request := testRequest([]byte("image"))
			request.Model = tt.model
			result, err := client.Extract(context.Background(), request)
			if calls.Load() != tt.wantCalls {
				t.Fatalf("calls = %d, want %d", calls.Load(), tt.wantCalls)
			}
			if tt.wantErr != "" {
				var providerError *providers.Error
				if !errors.As(err, &providerError) || providerError.Kind != tt.wantErr {
					t.Fatalf("err = %v, want %s", err, tt.wantErr)
				}
				return
			}
			if err != nil || result.Text != "<a>x</a>" || result.EffectiveModel != tt.model {
				t.Fatalf("result = %#v, err = %v", result, err)
			}
		})
	}
}

func TestIsGemini4(t *testing.T) {
	t.Parallel()
	tests := map[string]bool{
		"gemini-4-argon":                  true,
		"models/gemini-4-argon":           true,
		"gemini-4-argon-cyber-permissive": true,
		"gemini-3-pro-preview":            false,
		"gemini-2.5-pro":                  false,
	}
	for model, want := range tests {
		if got := IsGemini4(model); got != want {
			t.Errorf("IsGemini4(%q) = %v, want %v", model, got, want)
		}
	}
}

func TestNewClientRejectsOutputTokensAboveLimit(t *testing.T) {
	t.Parallel()
	if _, err := NewClient(Options{APIKey: staticKey("key"), MaxOutputTokens: maxOutputTokensLimit}); err != nil {
		t.Fatalf("limit rejected: %v", err)
	}
	if _, err := NewClient(Options{APIKey: staticKey("key"), MaxOutputTokens: maxOutputTokensLimit + 1}); err == nil {
		t.Fatal("limit + 1 accepted")
	}
}
