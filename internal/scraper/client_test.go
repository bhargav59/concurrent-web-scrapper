package scraper

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHTTPClient_Get(t *testing.T) {
	// Create a test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("<html><head><title>Test</title></head><body><h1>Hello</h1></body></html>"))
	}))
	defer server.Close()

	client := NewHTTPClient(5*time.Second, 3, []string{"TestAgent/1.0"})

	ctx := context.Background()
	resp, err := client.Get(ctx, server.URL)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got: %d", resp.StatusCode)
	}

	if resp.ContentType != "text/html" {
		t.Errorf("Expected content-type text/html, got: %s", resp.ContentType)
	}

	if resp.Body == "" {
		t.Error("Expected non-empty body")
	}
}

func TestHTTPClient_Retry(t *testing.T) {
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if attempts < 3 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("success"))
	}))
	defer server.Close()

	client := NewHTTPClient(5*time.Second, 3, []string{"TestAgent/1.0"})

	ctx := context.Background()
	resp, err := client.Get(ctx, server.URL)

	if err != nil {
		t.Fatalf("Expected success after retries, got: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got: %d", resp.StatusCode)
	}

	if attempts != 3 {
		t.Errorf("Expected 3 attempts, got: %d", attempts)
	}
}

func TestHTTPClient_Timeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewHTTPClient(100*time.Millisecond, 0, []string{"TestAgent/1.0"})

	ctx := context.Background()
	_, err := client.Get(ctx, server.URL)

	if err == nil {
		t.Error("Expected timeout error")
	}
}

func TestHTTPClient_ContextCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(5 * time.Second)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewHTTPClient(10*time.Second, 3, []string{"TestAgent/1.0"})

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	_, err := client.Get(ctx, server.URL)

	if err == nil {
		t.Error("Expected context cancellation error")
	}
}
