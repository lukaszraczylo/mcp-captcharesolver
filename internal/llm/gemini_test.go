package llm

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func geminiResponse(text string) []byte {
	b, _ := json.Marshal(map[string]any{
		"candidates": []map[string]any{
			{"content": map[string]any{
				"parts": []map[string]any{
					{"text": text},
				},
			}},
		},
	})
	return b
}

func TestGeminiVision(t *testing.T) {
	const testKey = "test-api-key-vision"
	imgData := []byte("fakeimagedata")
	imgB64 := base64.StdEncoding.EncodeToString(imgData)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Path, ":generateContent") {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if got := r.Header.Get("x-goog-api-key"); got != testKey {
			t.Errorf("x-goog-api-key = %q, want %q", got, testKey)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		raw, _ := json.Marshal(body)
		s := string(raw)
		if !strings.Contains(s, "inline_data") {
			t.Errorf("body missing inline_data: %s", s)
		}
		if !strings.Contains(s, imgB64) {
			t.Errorf("body missing image base64: %s", s)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(geminiResponse("motorcycle"))
	}))
	defer srv.Close()

	c := &geminiClient{
		http:  srv.Client(),
		base:  srv.URL,
		key:   testKey,
		model: "gemini-pro-vision",
	}

	got, err := c.Vision(context.Background(), "what is this?", []Image{
		{MediaType: "image/png", Data: imgData},
	}, Options{})
	if err != nil {
		t.Fatalf("Vision error: %v", err)
	}
	if got != "motorcycle" {
		t.Errorf("Vision = %q, want %q", got, "motorcycle")
	}
}

func TestGeminiTranscribe(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(geminiResponse("forty two"))
	}))
	defer srv.Close()

	c := &geminiClient{
		http:  srv.Client(),
		base:  srv.URL,
		key:   "test-key",
		model: "gemini-pro",
	}

	got, err := c.Transcribe(context.Background(), []byte("audiodata"), "audio.wav", Options{})
	if err != nil {
		t.Fatalf("Transcribe error: %v", err)
	}
	if got != "forty two" {
		t.Errorf("Transcribe = %q, want %q", got, "forty two")
	}
}

// Conformance test for lean4/CaptchaSolver/Audio.lean audioMIME_roundtrip.
func TestGeminiTranscribeMIME(t *testing.T) {
	tests := []struct {
		name     string
		filename string
		want     string
	}{
		{"good: wav", "audio.wav", "audio/wav"},
		{"good: mp3", "audio.mp3", "audio/mpeg"},
		{"edge: no extension", "audio", "audio/wav"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var body struct {
					Contents []struct {
						Parts []struct {
							InlineData struct {
								MimeType string `json:"mime_type"`
							} `json:"inline_data"`
						} `json:"parts"`
					} `json:"contents"`
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Errorf("decode request: %v", err)
				}
				for _, p := range body.Contents[0].Parts {
					if p.InlineData.MimeType != "" {
						got = p.InlineData.MimeType
					}
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write(geminiResponse("ok"))
			}))
			t.Cleanup(srv.Close)
			c := &geminiClient{http: srv.Client(), base: srv.URL, key: "k", model: "m"}
			if _, err := c.Transcribe(context.Background(), []byte("a"), tt.filename, Options{}); err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Fatalf("mime_type = %q, want %q", got, tt.want)
			}
		})
	}
}
