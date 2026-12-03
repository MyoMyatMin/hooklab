package hooks

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"unicode/utf8"
)

const maxBody = 64 * 1024

var errTooLarge = errors.New("payload exceeds 64 KiB")

func readPayload(r io.Reader) ([]byte, error) {
	if r == nil {
		return []byte{}, nil
	}
	b, err := io.ReadAll(io.LimitReader(r, maxBody+1))
	if err != nil {
		return nil, err
	}
	if len(b) > maxBody {
		return nil, errTooLarge
	}
	return b, nil
}

func encodeBody(b []byte) (string, string) {
	if !utf8.Valid(b) || strings.ContainsRune(string(b), 0) {
		return base64.StdEncoding.EncodeToString(b), "base64"
	}
	return string(b), "utf8"
}

func redact(values map[string][]string) string {
	clean := make(map[string][]string, len(values))
	for k, v := range values {
		key := strings.ToLower(k)
		sensitive := false
		for _, term := range []string{"authorization", "cookie", "token", "secret", "password", "api-key", "api_key", "apikey", "signature", "credential"} {
			if strings.Contains(key, term) {
				sensitive = true
				break
			}
		}
		if sensitive {
			clean[k] = []string{"[REDACTED]"}
		} else {
			clean[k] = v
		}
	}
	b, _ := json.Marshal(clean)
	return string(b)
}

func localAdmin(r *http.Request) bool {
	// Host validation also blocks browser DNS rebinding to a local server.
	peer, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil || !net.ParseIP(peer).IsLoopback() {
		return false
	}
	host := r.Host
	if host != "localhost:8000" && host != "127.0.0.1:8000" && host != "[::1]:8000" {
		return false
	}
	if r.Header.Get("X-HookLab-Client") != "dashboard" {
		return false
	}
	if origin := r.Header.Get("Origin"); origin != "" && origin != "http://"+host {
		return false
	}
	return r.Header.Get("Sec-Fetch-Site") != "cross-site"
}
