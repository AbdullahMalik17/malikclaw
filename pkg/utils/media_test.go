package utils

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func TestDownloadFile_SSRFProtection(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/redirect" {
			http.Redirect(w, r, "http://127.0.0.1:1/nope", http.StatusFound)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("safe-content"))
	}))
	defer srv.Close()

	blockedURLs := []string{
		"http://169.254.169.254/latest/meta-data/",
		"http://127.0.0.1:8080/secret",
		"file:///etc/passwd",
		srv.URL + "/ok", // loopback blocked when AllowLocalhost=false
	}

	for _, u := range blockedURLs {
		if got := DownloadFile(u, "test.txt", DownloadOptions{Timeout: 2 * time.Second}); got != "" {
			_ = os.Remove(got)
			t.Fatalf("DownloadFile(%q) should have been blocked, got %q", u, got)
		}
	}

	t.Run("allows loopback only when opted in", func(t *testing.T) {
		got := DownloadFile(srv.URL+"/ok", "test.txt", DownloadOptions{
			Timeout:        2 * time.Second,
			AllowLocalhost: true,
		})
		if got == "" {
			t.Fatal("expected DownloadFile to succeed with AllowLocalhost=true")
		}
		defer os.Remove(got)

		data, err := os.ReadFile(got)
		if err != nil {
			t.Fatal(err)
		}
		if string(data) != "safe-content" {
			t.Fatalf("got %q, want %q", string(data), "safe-content")
		}
	})
}
