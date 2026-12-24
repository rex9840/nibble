package main

import (
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestUpdate(t *testing.T) {
	served := []byte("new version")
	sum := sha256.Sum256(served)
	body := served
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/SHA256SUMS" {
			fmt.Fprintf(w, "%x  %s\n", sum, asset())
			return
		}
		w.Write(body)
	}))
	defer s.Close()
	exe := filepath.Join(t.TempDir(), "nibble")
	check := func(want, content string) {
		t.Helper()
		got := update(s.URL, exe)
		b, _ := os.ReadFile(exe)
		if got != want || string(b) != content {
			t.Fatalf("got %q with %q, want %q with %q", got, b, want, content)
		}
	}
	os.WriteFile(exe, []byte("old"), 0o755)
	body = []byte("tampered")
	check("update failed", "old")
	body = served
	check("now reopen me", "new version")
	check("up to date", "new version")
}
