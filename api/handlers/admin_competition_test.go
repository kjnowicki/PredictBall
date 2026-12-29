package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"predictball_api/models"
	footballdata "predictball_api/models/football-data"
	"predictball_api/services"
)

// stubAdminCompetitionService embeds the interface so only the competition
// methods used by HandleAddCompetition need implementations.
type stubAdminCompetitionService struct {
	services.APIService
	footballID      string
	basketballCalls [][3]string // each entry: compID, name, slug
	basketballErr   error
}

func (s *stubAdminCompetitionService) AddCompetition(ctx context.Context, compID string) (*footballdata.Competition, error) {
	s.footballID = compID
	return &footballdata.Competition{ID: 2001, Code: "DSA", Name: "Bundesliga"}, nil
}

func (s *stubAdminCompetitionService) AddBasketballCompetition(ctx context.Context, compID, name, slug string) error {
	s.basketballCalls = append(s.basketballCalls, [3]string{compID, name, slug})
	return s.basketballErr
}

func newAdminAddCompetitionRequest(t *testing.T, body string) *http.Request {
	t.Helper()
	t.Setenv("ADMIN_TOKEN", "test-admin-token")
	req := httptest.NewRequest(http.MethodPost, "/admin/competition/add", strings.NewReader(body))
	req.Header.Set("X-Admin-Token", "test-admin-token")
	req.Header.Set("Content-Type", "application/json")
	return req
}

func TestHandleAddCompetition_BasketballSport(t *testing.T) {
	stub := &stubAdminCompetitionService{}
	h := &APIHandler{Service: stub}

	req := newAdminAddCompetitionRequest(t, `{"id":"NBA","sport":"basketball","name":"National Basketball Association","slug":"nba"}`)
	rec := httptest.NewRecorder()
	h.HandleAddCompetition(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body: %s)", rec.Code, rec.Body.String())
	}
	if len(stub.basketballCalls) != 1 || stub.basketballCalls[0] != [3]string{"NBA", "National Basketball Association", "nba"} {
		t.Errorf("AddBasketballCompetition calls = %v, want one call with (NBA, National Basketball Association, nba)", stub.basketballCalls)
	}
	if stub.footballID != "" {
		t.Errorf("football AddCompetition must not run for basketball registration, got %q", stub.footballID)
	}
}

func TestHandleAddCompetition_UnknownSportRejected(t *testing.T) {
	stub := &stubAdminCompetitionService{}
	h := &APIHandler{Service: stub}

	req := newAdminAddCompetitionRequest(t, `{"id":"Wimbledon","sport":"tennis"}`)
	rec := httptest.NewRecorder()
	h.HandleAddCompetition(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	if len(stub.basketballCalls) != 0 || stub.footballID != "" {
		t.Error("no service method should be called for an unknown sport")
	}
}

func TestHandleGetSports(t *testing.T) {
	h := &APIHandler{Service: &stubAdminCompetitionService{}}

	req := httptest.NewRequest(http.MethodGet, "/sports", nil)
	rec := httptest.NewRecorder()
	h.HandleGetSports(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var sports []services.SportInfo
	if err := json.Unmarshal(rec.Body.Bytes(), &sports); err != nil {
		t.Fatal(err)
	}
	hasFootball, hasBasketball := false, false
	for _, s := range sports {
		switch s.Code {
		case models.SportFootball:
			hasFootball = true
		case models.SportBasketball:
			hasBasketball = true
		}
	}
	if !hasFootball || !hasBasketball {
		t.Errorf("GET /sports = %+v, want both football and basketball", sports)
	}
}

func TestHandleAddCompetition_DefaultsToFootball(t *testing.T) {
	stub := &stubAdminCompetitionService{}
	h := &APIHandler{Service: stub}

	req := newAdminAddCompetitionRequest(t, `{"id":"2001"}`)
	rec := httptest.NewRecorder()
	h.HandleAddCompetition(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if stub.footballID != "2001" {
		t.Errorf("AddCompetition called with %q, want 2001", stub.footballID)
	}
	if len(stub.basketballCalls) != 0 {
		t.Error("basketball registration must not run when no sport is given")
	}
}
