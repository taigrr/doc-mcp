package mcp

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDownloadWithLimit_ChunkedBoundary(t *testing.T) {
	const limit = 16
	for _, size := range []int{limit, limit + 1} {
		t.Run(fmt.Sprintf("bytes=%d", size), func(t *testing.T) {
			body := strings.Repeat("x", size)
			server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
				// Flush headers before writing so the response has no Content-Length.
				writer.(http.Flusher).Flush()
				fmt.Fprint(writer, body)
			}))
			defer server.Close()
			data, err := downloadWithLimit(context.Background(), server.URL, limit)
			if size > limit {
				if err == nil || !strings.Contains(err.Error(), "file too large") {
					t.Fatalf("expected streamed size rejection, got data=%q, err=%v", data, err)
				}
				if data != nil {
					t.Fatalf("oversized download returned partial data: %q", data)
				}
				return
			}
			if err != nil || string(data) != body {
				t.Fatalf("exact-limit download = %q, %v; want %q, nil", data, err, body)
			}
		})
	}
}

func TestDownloadWithLimit_CancelDuringBody(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		fmt.Fprint(writer, "partial")
		writer.(http.Flusher).Flush()
		cancel()
		<-request.Context().Done()
	}))
	defer server.Close()
	data, err := downloadWithLimit(ctx, server.URL, 1024)
	if err == nil || !strings.Contains(err.Error(), context.Canceled.Error()) {
		t.Fatalf("expected cancellation error, got data=%q, err=%v", data, err)
	}
	if data != nil {
		t.Fatalf("cancelled download returned partial data: %q", data)
	}
}

func TestDownloadWithLimit_TruncatedBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Length", "100")
		fmt.Fprint(writer, "partial")
	}))
	defer server.Close()
	data, err := downloadWithLimit(context.Background(), server.URL, 1024)
	if err == nil || !strings.Contains(err.Error(), "failed to read response") {
		t.Fatalf("expected read error, got data=%q, err=%v", data, err)
	}
	if data != nil {
		t.Fatalf("truncated download returned partial data: %q", data)
	}
}
