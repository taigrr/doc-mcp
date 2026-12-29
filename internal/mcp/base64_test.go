package mcp

import (
	"bytes"
	"context"
	"testing"
)

func TestDecodeBase64_EncodingBoundaries(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []byte
	}{
		{"standard one byte padded", "/w==", []byte{0xff}},
		{"standard one byte raw", "/w", []byte{0xff}},
		{"URL one byte padded", "_w==", []byte{0xff}},
		{"URL one byte raw", "_w", []byte{0xff}},
		{"standard two bytes padded", "+/8=", []byte{0xfb, 0xff}},
		{"standard two bytes raw", "+/8", []byte{0xfb, 0xff}},
		{"URL two bytes padded", "-_8=", []byte{0xfb, 0xff}},
		{"URL two bytes raw", "-_8", []byte{0xfb, 0xff}},
		{"standard complete group", "+///", []byte{0xfb, 0xff, 0xff}},
		{"URL complete group", "-___", []byte{0xfb, 0xff, 0xff}},
		{"embedded zero bytes", "AAABAA==", []byte{0, 0, 1, 0}},
		{"CRLF wrapped standard", "+/\r\n8=\r\n", []byte{0xfb, 0xff}},
		{"CRLF wrapped raw URL", "-_\r\n8", []byte{0xfb, 0xff}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := decodeBase64(test.input)
			if err != nil || !bytes.Equal(got, test.want) {
				t.Fatalf("decodeBase64(%q) = %x, %v; want %x, nil", test.input, got, err, test.want)
			}
		})
	}
}

func TestDecodeBase64_RejectsMalformedSuffix(t *testing.T) {
	// Each input starts with a decodable quartet. A decoder must discard that
	// partial output when the suffix is invalid, even after trying fallbacks.
	for _, input := range []string{
		"SGVsbG8!", "SGVsbG8=trailing", "SGVsA", "SGVsbG8===",
		"SGVs bG8=", "SGVs\tbG8=", "SGVs+/__", "SGVs-_//",
	} {
		t.Run(input, func(t *testing.T) {
			got, err := decodeBase64(input)
			if err == nil || got != nil {
				t.Fatalf("decodeBase64(%q) = %x, %v; want nil data and error", input, got, err)
			}
			result, structured, err := (&Server{}).crackBase64(context.Background(), nil, CrackBase64Args{Data: input})
			if err != nil || structured != nil || result == nil {
				t.Fatalf("unexpected tool response: result=%v structured=%v err=%v", result, structured, err)
			}
			if !result.IsError || len(result.Content) != 1 {
				t.Fatalf("expected single tool error content, got %+v", result)
			}
			if got := resultText(t, result); got != "Error: Error decoding base64: invalid base64 encoding" {
				t.Fatalf("unexpected error response: %q", got)
			}
		})
	}
}
