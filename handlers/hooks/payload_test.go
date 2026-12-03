package hooks

import (
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPayloadLimit(t *testing.T) {
	if b, err := readPayload(strings.NewReader(strings.Repeat("a", maxBody))); err != nil || len(b) != maxBody {
		t.Fatalf("boundary: %d %v", len(b), err)
	}
	if _, err := readPayload(strings.NewReader(strings.Repeat("a", maxBody+1))); !errors.Is(err, errTooLarge) {
		t.Fatalf("want size error, got %v", err)
	}
}
func TestBinaryBody(t *testing.T) {
	if b, encoding := encodeBody([]byte{0, 255}); b != "AP8=" || encoding != "base64" {
		t.Fatalf("%q %q", b, encoding)
	}
	if b, encoding := encodeBody([]byte("hello")); b != "hello" || encoding != "utf8" {
		t.Fatalf("%q %q", b, encoding)
	}
}
func TestRedaction(t *testing.T) {
	var got map[string][]string
	err := json.Unmarshal([]byte(redact(map[string][]string{"Authorization": {"secret"}, "X-API-Key": {"key"}, "source": {"demo"}})), &got)
	if err != nil || got["Authorization"][0] != "[REDACTED]" || got["X-API-Key"][0] != "[REDACTED]" || got["source"][0] != "demo" {
		t.Fatalf("%v %v", got, err)
	}
}
func TestLocalDashboardGuard(t *testing.T) {
	r := httptest.NewRequest("GET", "http://localhost:8000/api/hooklab/endpoints", nil)
	r.RemoteAddr = "127.0.0.1:12345"
	if localAdmin(r) {
		t.Fatal("missing header allowed")
	}
	r.Header.Set("X-HookLab-Client", "dashboard")
	if !localAdmin(r) {
		t.Fatal("local request denied")
	}
	r.Header.Set("Origin", "https://evil.example")
	if localAdmin(r) {
		t.Fatal("cross-origin request allowed")
	}
	r.Header.Del("Origin")
	r.Host = "evil.example:8000"
	if localAdmin(r) {
		t.Fatal("invalid host allowed")
	}
	r.Host = "localhost:8000"
	r.RemoteAddr = "192.168.1.1:12345"
	if localAdmin(r) {
		t.Fatal("non-local peer allowed")
	}
}
