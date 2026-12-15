package mcp

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	gomcp "github.com/modelcontextprotocol/go-sdk/mcp"
)

// Exercise the real document parser through every input handler, not just the
// formatter: pagination arguments must survive the extraction boundary.
func TestExtractionHandlersTextPagination(t *testing.T) {
	const document = "Hello 世界!"
	path := filepath.Join(t.TempDir(), "document.txt")
	if err := os.WriteFile(path, []byte(document), 0600); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/document.txt" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte(document))
	}))
	defer server.Close()
	handler := &Server{}
	inputs := []struct {
		name string
		call func(int, int, int) (*gomcp.CallToolResult, any, error)
	}{
		{"file", func(maxChars, page, pageSize int) (*gomcp.CallToolResult, any, error) {
			return handler.crackFile(context.Background(), nil, CrackFileArgs{Path: path, MaxChars: maxChars, Page: page, PageSize: pageSize})
		}},
		{"url", func(maxChars, page, pageSize int) (*gomcp.CallToolResult, any, error) {
			return handler.crackURL(context.Background(), nil, CrackURLArgs{URL: server.URL + "/document.txt", MaxChars: maxChars, Page: page, PageSize: pageSize})
		}},
		{"base64", func(maxChars, page, pageSize int) (*gomcp.CallToolResult, any, error) {
			return handler.crackBase64(context.Background(), nil, CrackBase64Args{Data: base64.StdEncoding.EncodeToString([]byte(document)), MaxChars: maxChars, Page: page, PageSize: pageSize})
		}},
	}
	cases := []struct {
		name                     string
		maxChars, page, pageSize int
		want                     string
	}{
		{"unicode page with character limit", 2, 2, 5, "Document Type: TXT\n\n--- Content ---\n 世\n\n--- Page 2/2 (10 total chars) ---"},
		{"unlimited ignores pagination", -1, 2, 5, "Document Type: TXT\n\n--- Content ---\nHello 世界!\n"},
	}
	for _, input := range inputs {
		t.Run(input.name, func(t *testing.T) {
			for _, test := range cases {
				t.Run(test.name, func(t *testing.T) {
					result, structured, err := input.call(test.maxChars, test.page, test.pageSize)
					if err != nil {
						t.Fatal(err)
					}
					if result == nil {
						t.Fatal("nil result")
					}
					if result.IsError || structured != nil || len(result.Content) != 1 {
						t.Fatalf("unexpected result: %+v, structured: %v", result, structured)
					}
					if got := resultText(t, result); got != test.want {
						t.Fatalf("output = %q, want %q", got, test.want)
					}
				})
			}
		})
	}
}
