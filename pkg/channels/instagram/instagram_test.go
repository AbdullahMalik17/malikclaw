package instagram

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AbdullahMalik17/malikclaw/pkg/config"
)

func TestServeHTTP_Verification(t *testing.T) {
	ch := &Channel{
		config: &config.InstagramConfig{
			VerifyToken: "secret-verify-token",
		},
	}

	t.Run("valid verification sets plain text and nosniff headers", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/webhook/instagram?hub.mode=subscribe&hub.verify_token=secret-verify-token&hub.challenge=%3Cscript%3Ealert(1)%3C/script%3E", nil)
		rec := httptest.NewRecorder()

		ch.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		if ct := rec.Header().Get("Content-Type"); ct != "text/plain; charset=utf-8" {
			t.Fatalf("Content-Type = %q, want %q", ct, "text/plain; charset=utf-8")
		}
		if xcto := rec.Header().Get("X-Content-Type-Options"); xcto != "nosniff" {
			t.Fatalf("X-Content-Type-Options = %q, want %q", xcto, "nosniff")
		}
		if rec.Body.String() != "<script>alert(1)</script>" {
			t.Fatalf("body = %q, want %q", rec.Body.String(), "<script>alert(1)</script>")
		}
	})

	t.Run("wrong verify token returns 403", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/webhook/instagram?hub.mode=subscribe&hub.verify_token=wrong&hub.challenge=abc", nil)
		rec := httptest.NewRecorder()

		ch.ServeHTTP(rec, req)

		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusForbidden)
		}
	})

	t.Run("empty configured verify token rejects empty token", func(t *testing.T) {
		emptyCh := &Channel{config: &config.InstagramConfig{VerifyToken: ""}}
		req := httptest.NewRequest(http.MethodGet, "/webhook/instagram?hub.mode=subscribe&hub.verify_token=&hub.challenge=abc", nil)
		rec := httptest.NewRecorder()

		emptyCh.ServeHTTP(rec, req)

		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusForbidden)
		}
	})
}
