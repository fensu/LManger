package redisops

import (
	"bytes"
	"compress/gzip"
	"testing"
)

func TestDecodeJavaString(t *testing.T) {
	// Exact payload format from Spring Data Redis JdkSerializationRedisSerializer:
	// AC ED 00 05 74 00 1B "20241224014952451f5653df600"
	expected := "20241224014952451f5653df600"
	raw := encodeJavaString(expected)

	decoded, enc, hexStr := decodeDisplayValue(raw)
	if enc != "java-string" {
		t.Fatalf("expected encoding java-string, got %q", enc)
	}
	if decoded != expected {
		t.Fatalf("expected decoded %q, got %q", expected, decoded)
	}
	if hexStr == "" {
		t.Fatalf("expected non-empty hex representation")
	}
}

func TestDecodeUTF8(t *testing.T) {
	raw := `{"user":"张三","id":1001}`
	decoded, enc, hexStr := decodeDisplayValue(raw)
	if enc != "utf8" {
		t.Fatalf("expected encoding utf8, got %q", enc)
	}
	if decoded != raw {
		t.Fatalf("expected decoded %q, got %q", raw, decoded)
	}
	if hexStr != "" {
		t.Fatalf("expected empty hex for plain utf8, got %q", hexStr)
	}
}

func TestDecodeGzip(t *testing.T) {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	_, _ = gz.Write([]byte(`{"hello":"world"}`))
	_ = gz.Close()

	decoded, enc, hexStr := decodeDisplayValue(buf.String())
	if enc != "gzip" {
		t.Fatalf("expected encoding gzip, got %q", enc)
	}
	if decoded != `{"hello":"world"}` {
		t.Fatalf("expected decompressed json, got %q", decoded)
	}
	if hexStr == "" {
		t.Fatalf("expected non-empty hex for gzip")
	}
}

func TestDecodeBinary(t *testing.T) {
	raw := string([]byte{0x00, 0x01, 0xFF, 0xFE, 0x10})
	_, enc, hexStr := decodeDisplayValue(raw)
	if enc != "binary" {
		t.Fatalf("expected encoding binary, got %q", enc)
	}
	if hexStr == "" {
		t.Fatalf("expected non-empty hex for binary")
	}
}
