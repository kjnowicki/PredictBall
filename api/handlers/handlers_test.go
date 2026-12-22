package handlers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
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
