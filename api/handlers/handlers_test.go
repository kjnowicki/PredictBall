package handlers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"predictball_api/models"
	"predictball_api/services"
)

// stubMatchService embeds the interface so only GetMatch needs an
// implementation for the HandleGetMatch tests.
type stubMatchService struct {
	services.APIService
	err error
}

func (s *stubMatchService) GetMatch(ctx context.Context, compID string, matchID string) (*models.Match, error) {
	return nil, s.err
}

func TestHandleGetMatch_NotFoundMapsTo404(t *testing.T) {
	stub := &stubMatchService{
		err: fmt.Errorf("%w: basketball match 999 is not in the schedule", services.ErrMatchNotFound),
	}
	h := &APIHandler{Service: stub}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /competition/{compId}/match/{matchId}", h.HandleGetMatch)

	req := httptest.NewRequest(http.MethodGet, "/competition/NBA/match/999", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

func TestHandleGetMatch_OtherErrorsStay500(t *testing.T) {
	stub := &stubMatchService{err: errors.New("espn unreachable")}
	h := &APIHandler{Service: stub}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /competition/{compId}/match/{matchId}", h.HandleGetMatch)

	req := httptest.NewRequest(http.MethodGet, "/competition/NBA/match/999", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}

func TestAuthMiddleware_SuperfluousWriteHeader(t *testing.T) {
	handler := &APIHandler{}

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	middleware := handler.AuthMiddleware(nextHandler)

	req := httptest.NewRequest(http.MethodGet, "/user/profile", nil)
	rec := httptest.NewRecorder()

	middleware.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("expected status code %d, got %d", http.StatusUnauthorized, rec.Code)
	}
}

func TestStatusResponseWriter_DoubleWriteHeader(t *testing.T) {
	rec := httptest.NewRecorder()
	sw := &statusResponseWriter{ResponseWriter: rec, statusCode: http.StatusOK}

	sw.WriteHeader(http.StatusUnauthorized)
	sw.WriteHeader(http.StatusUnauthorized)

	if sw.statusCode != http.StatusUnauthorized {
		t.Errorf("expected status code %d, got %d", http.StatusUnauthorized, sw.statusCode)
	}
}

func TestCorsMiddleware_AllowedOriginsEnv(t *testing.T) {
	okHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	t.Run("defaults when ALLOWED_ORIGINS is unset", func(t *testing.T) {
		t.Setenv("ALLOWED_ORIGINS", "")

		req := httptest.NewRequest(http.MethodOptions, "/competitions", nil)
		req.Header.Set("Origin", "https://predict-ball.eu")
		rec := httptest.NewRecorder()

		corsMiddleware(okHandler).ServeHTTP(rec, req)

		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "https://predict-ball.eu" {
			t.Errorf("expected default origin allowed, got %q", got)
		}

		reqTest := httptest.NewRequest(http.MethodOptions, "/competitions", nil)
		reqTest.Header.Set("Origin", "https://test.predict-ball.eu")
		recTest := httptest.NewRecorder()

		corsMiddleware(okHandler).ServeHTTP(recTest, reqTest)

		if got := recTest.Header().Get("Access-Control-Allow-Origin"); got != "" {
			t.Errorf("expected test origin disallowed by default, got %q", got)
		}
	})

	t.Run("uses ALLOWED_ORIGINS env var when set", func(t *testing.T) {
		t.Setenv("ALLOWED_ORIGINS", " https://test.predict-ball.eu/ , http://localhost:4200 ")

		req := httptest.NewRequest(http.MethodOptions, "/competitions", nil)
		req.Header.Set("Origin", "https://test.predict-ball.eu")
		rec := httptest.NewRecorder()

		corsMiddleware(okHandler).ServeHTTP(rec, req)

		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "https://test.predict-ball.eu" {
			t.Errorf("expected test origin allowed, got %q", got)
		}

		reqProd := httptest.NewRequest(http.MethodOptions, "/competitions", nil)
		reqProd.Header.Set("Origin", "https://predict-ball.eu")
		recProd := httptest.NewRecorder()

		corsMiddleware(okHandler).ServeHTTP(recProd, reqProd)

		if got := recProd.Header().Get("Access-Control-Allow-Origin"); got != "" {
			t.Errorf("expected prod origin disallowed when not in ALLOWED_ORIGINS, got %q", got)
		}
	})
}

func TestSessionCookieSettings_CookieSameSiteEnv(t *testing.T) {
	t.Run("defaults to SameSiteLax and unpartitioned when COOKIE_SAMESITE is unset", func(t *testing.T) {
		t.Setenv("COOKIE_SAMESITE", "")
		t.Setenv("COOKIE_PARTITIONED", "")
		req := httptest.NewRequest(http.MethodPost, "/user/authenticate", nil)
		req.Header.Set("Origin", "https://predict-ball.eu")

		secure, sameSite, partitioned := sessionCookieSettings(req)
		if !secure || sameSite != http.SameSiteLaxMode || partitioned {
			t.Errorf("expected secure=true sameSite=Lax partitioned=false, got secure=%v sameSite=%v partitioned=%v", secure, sameSite, partitioned)
		}
	})

	t.Run("uses SameSiteNone, forces Secure, and sets Partitioned when COOKIE_SAMESITE=none", func(t *testing.T) {
		t.Setenv("COOKIE_SAMESITE", "none")
		t.Setenv("COOKIE_PARTITIONED", "")
		req := httptest.NewRequest(http.MethodPost, "/user/authenticate", nil)

		secure, sameSite, partitioned := sessionCookieSettings(req)
		if !secure || sameSite != http.SameSiteNoneMode || !partitioned {
			t.Errorf("expected secure=true sameSite=None partitioned=true, got secure=%v sameSite=%v partitioned=%v", secure, sameSite, partitioned)
		}

		h := &APIHandler{SessionEncryptor: NewSessionEncryptor()}
		rec := httptest.NewRecorder()
		h.setSessionCookie(rec, req, 42)
		setCookie := rec.Header().Get("Set-Cookie")
		for _, attr := range []string{"SameSite=None", "Secure", "Partitioned"} {
			if !strings.Contains(setCookie, attr) {
				t.Errorf("expected Set-Cookie header to contain %q, got %q", attr, setCookie)
			}
		}

		logoutRec := httptest.NewRecorder()
		h.HandleLogout(logoutRec, req)
		logoutCookie := logoutRec.Header().Get("Set-Cookie")
		for _, attr := range []string{"Max-Age=0", "SameSite=None", "Secure", "Partitioned"} {
			if !strings.Contains(logoutCookie, attr) {
				t.Errorf("expected logout Set-Cookie header to contain %q, got %q", attr, logoutCookie)
			}
		}
	})

	t.Run("allows overriding Partitioned via COOKIE_PARTITIONED", func(t *testing.T) {
		t.Setenv("COOKIE_SAMESITE", "none")
		t.Setenv("COOKIE_PARTITIONED", "false")
		req := httptest.NewRequest(http.MethodPost, "/user/authenticate", nil)

		secure, sameSite, partitioned := sessionCookieSettings(req)
		if !secure || sameSite != http.SameSiteNoneMode || partitioned {
			t.Errorf("expected secure=true sameSite=None partitioned=false, got secure=%v sameSite=%v partitioned=%v", secure, sameSite, partitioned)
		}

		t.Setenv("COOKIE_SAMESITE", "lax")
		t.Setenv("COOKIE_PARTITIONED", "true")
		secure, sameSite, partitioned = sessionCookieSettings(req)
		if !secure || sameSite != http.SameSiteLaxMode || !partitioned {
			t.Errorf("expected secure=true sameSite=Lax partitioned=true, got secure=%v sameSite=%v partitioned=%v", secure, sameSite, partitioned)
		}
	})
}
