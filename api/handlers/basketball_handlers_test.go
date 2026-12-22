package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"predictball_api/services"
)

// stubBasketballService embeds the interface so only the basketball methods
// used by these handlers need implementations.
type stubBasketballService struct {
	services.APIService
	competitions []services.BasketballLeague
	games        *services.BasketballGamesResponse
	gamesErr     error
	lastCompID   string
}

func (s *stubBasketballService) GetBasketballCompetitions(ctx context.Context) ([]services.BasketballLeague, error) {
	return s.competitions, nil
}

func (s *stubBasketballService) GetBasketballGames(ctx context.Context, compID string) (*services.BasketballGamesResponse, error) {
	s.lastCompID = compID
	return s.games, s.gamesErr
}

func TestHandleGetBasketballCompetitions(t *testing.T) {
	stub := &stubBasketballService{
		competitions: []services.BasketballLeague{{ID: "NBA", Name: "NBA", Sport: "nba"}},
	}
	h := &APIHandler{Service: stub}

	req := httptest.NewRequest(http.MethodGet, "/basketball/competitions", nil)
	rec := httptest.NewRecorder()
	h.HandleGetBasketballCompetitions(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var leagues []services.BasketballLeague
	if err := json.Unmarshal(rec.Body.Bytes(), &leagues); err != nil {
		t.Fatal(err)
	}
	if len(leagues) != 1 || leagues[0].ID != "NBA" {
		t.Errorf("unexpected leagues payload: %s", rec.Body.String())
	}
}

func TestHandleGetBasketballGames(t *testing.T) {
	games := &services.BasketballGamesResponse{
		CompetitionID: "NBA",
		GameDays: []services.BasketballGameDayDTO{
			{GameDay: "2026-12-12", Games: []services.BasketballGameDTO{{ID: 401772891}}},
		},
	}
	stub := &stubBasketballService{games: games}
	h := &APIHandler{Service: stub}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /basketball/competitions/{compId}/games", h.HandleGetBasketballGames)

	req := httptest.NewRequest(http.MethodGet, "/basketball/competitions/NBA/games", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if stub.lastCompID != "NBA" {
		t.Errorf("compId passed to service = %q, want NBA", stub.lastCompID)
	}
	var decoded services.BasketballGamesResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.CompetitionID != "NBA" || len(decoded.GameDays) != 1 {
		t.Errorf("unexpected payload: %s", rec.Body.String())
	}
}

func TestHandleGetBasketballGames_ServiceError(t *testing.T) {
	stub := &stubBasketballService{gamesErr: errors.New("espn unreachable")}
	h := &APIHandler{Service: stub}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /basketball/competitions/{compId}/games", h.HandleGetBasketballGames)

	req := httptest.NewRequest(http.MethodGet, "/basketball/competitions/NBA/games", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}