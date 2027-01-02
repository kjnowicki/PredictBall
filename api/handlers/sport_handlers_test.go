package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"testing"

	"predictball_api/models"
	"predictball_api/services"
)

// stubSportService backs the generic /sport/{code}/... handlers; sport and
// competition ownership checks run against the real catalog via SportForCode.
type stubSportService struct {
	services.APIService
	competitions []models.CompetitionEntry
	schedule     []models.Match
	match        *models.Match
	scoring      *models.ScoringSystem
	scoringErr   error
	games        *services.BasketballGamesResponse
	gamesErr     error
	lastSport    string
	lastCompID   string
	lastMatchID  string
}

func (s *stubSportService) GetCompetitionsForSport(ctx context.Context, sport string) ([]models.CompetitionEntry, error) {
	s.lastSport = sport
	return s.competitions, nil
}

func (s *stubSportService) GetMatchSchedule(ctx context.Context, compID string, season ...string) ([]models.Match, error) {
	s.lastCompID = compID
	return s.schedule, nil
}

func (s *stubSportService) GetMatch(ctx context.Context, compID string, matchID string) (*models.Match, error) {
	s.lastCompID = compID
	s.lastMatchID = matchID
	return s.match, nil
}

func (s *stubSportService) GetScoringSystemForSport(ctx context.Context, sport string) (*models.ScoringSystem, error) {
	s.lastSport = sport
	return s.scoring, s.scoringErr
}

func (s *stubSportService) GetBasketballGames(ctx context.Context, compID string) (*services.BasketballGamesResponse, error) {
	s.lastCompID = compID
	return s.games, s.gamesErr
}

func mixedSportCatalog() []models.CompetitionEntry {
	return []models.CompetitionEntry{
		nbaCatalogEntry(),
		{ID: "2001", Code: "DSA", Name: "Bundesliga", Sport: models.SportFootball, Source: models.CompetitionSource{Type: "football-data"}},
	}
}

func TestHandleGetSportCompetitions(t *testing.T) {
	chdirTempWithCatalog(t, mixedSportCatalog())
	stub := &stubSportService{competitions: []models.CompetitionEntry{
		{ID: "2001", Code: "DSA", Name: "Bundesliga", Sport: models.SportFootball},
	}}
	h := &APIHandler{Service: stub}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /sport/{code}/competitions", h.HandleGetSportCompetitions)

	t.Run("returns the sport's catalog entries", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/sport/football/competitions", nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if stub.lastSport != models.SportFootball {
			t.Errorf("sport passed to service = %q, want football", stub.lastSport)
		}
		var entries []models.CompetitionEntry
		if err := json.Unmarshal(rec.Body.Bytes(), &entries); err != nil {
			t.Fatal(err)
		}
		if len(entries) != 1 || entries[0].ID != "2001" {
			t.Errorf("unexpected payload: %s", rec.Body.String())
		}
	})

	t.Run("sport code is normalized to the registered casing", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/sport/Football/competitions", nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if stub.lastSport != models.SportFootball {
			t.Errorf("sport passed to service = %q, want canonical football", stub.lastSport)
		}
	})

	t.Run("unknown sport is 404", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/sport/tennis/competitions", nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Errorf("status = %d, want 404", rec.Code)
		}
	})
}

func TestHandleGetSportSchedule(t *testing.T) {
	chdirTempWithCatalog(t, mixedSportCatalog())

	t.Run("returns the schedule for a matching competition", func(t *testing.T) {
		stub := &stubSportService{schedule: []models.Match{{ID: 7}}}
		h := &APIHandler{Service: stub}
		mux := http.NewServeMux()
		mux.HandleFunc("GET /sport/{code}/competition/{compId}/schedule", h.HandleGetSportSchedule)

		req := httptest.NewRequest(http.MethodGet, "/sport/football/competition/2001/schedule", nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if stub.lastCompID != "2001" {
			t.Errorf("compId passed to service = %q, want 2001", stub.lastCompID)
		}
	})

	t.Run("competition from another sport is 400", func(t *testing.T) {
		stub := &stubSportService{}
		h := &APIHandler{Service: stub}
		mux := http.NewServeMux()
		mux.HandleFunc("GET /sport/{code}/competition/{compId}/schedule", h.HandleGetSportSchedule)

		req := httptest.NewRequest(http.MethodGet, "/sport/football/competition/NBA/schedule", nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", rec.Code)
		}
		if stub.lastCompID != "" {
			t.Errorf("service must not be called on mismatch, compId = %q", stub.lastCompID)
		}
	})

	t.Run("unknown sport is 404", func(t *testing.T) {
		stub := &stubSportService{}
		h := &APIHandler{Service: stub}
		mux := http.NewServeMux()
		mux.HandleFunc("GET /sport/{code}/competition/{compId}/schedule", h.HandleGetSportSchedule)

		req := httptest.NewRequest(http.MethodGet, "/sport/tennis/competition/2001/schedule", nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Errorf("status = %d, want 404", rec.Code)
		}
	})
}

func TestHandleGetSportMatch(t *testing.T) {
	chdirTempWithCatalog(t, mixedSportCatalog())

	t.Run("returns the match for a matching competition", func(t *testing.T) {
		stub := &stubSportService{match: &models.Match{ID: 401772891}}
		h := &APIHandler{Service: stub}
		mux := http.NewServeMux()
		mux.HandleFunc("GET /sport/{code}/competition/{compId}/match/{matchId}", h.HandleGetSportMatch)

		req := httptest.NewRequest(http.MethodGet, "/sport/basketball/competition/NBA/match/401772891", nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if stub.lastCompID != "NBA" || stub.lastMatchID != "401772891" {
			t.Errorf("service args = (%q, %q), want (NBA, 401772891)", stub.lastCompID, stub.lastMatchID)
		}
	})

	t.Run("competition from another sport is 400", func(t *testing.T) {
		stub := &stubSportService{}
		h := &APIHandler{Service: stub}
		mux := http.NewServeMux()
		mux.HandleFunc("GET /sport/{code}/competition/{compId}/match/{matchId}", h.HandleGetSportMatch)

		req := httptest.NewRequest(http.MethodGet, "/sport/football/competition/NBA/match/1", nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want 400", rec.Code)
		}
		if stub.lastMatchID != "" {
			t.Errorf("service must not be called on mismatch, matchId = %q", stub.lastMatchID)
		}
	})
}

func TestHandleGetSportScoringSystem(t *testing.T) {
	chdirTempWithCatalog(t, mixedSportCatalog())

	t.Run("returns the sport's scoring config", func(t *testing.T) {
		stub := &stubSportService{scoring: &models.ScoringSystem{ScoreExact: 5}}
		h := &APIHandler{Service: stub}
		mux := http.NewServeMux()
		mux.HandleFunc("GET /sport/{code}/scoring-system", h.HandleGetSportScoringSystem)

		req := httptest.NewRequest(http.MethodGet, "/sport/basketball/scoring-system", nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if stub.lastSport != models.SportBasketball {
			t.Errorf("sport passed to service = %q, want basketball", stub.lastSport)
		}
	})

	t.Run("missing sport config is 404", func(t *testing.T) {
		stub := &stubSportService{scoringErr: fmt.Errorf("open data/scoring/tennis.json: %w", fs.ErrNotExist)}
		h := &APIHandler{Service: stub}
		mux := http.NewServeMux()
		mux.HandleFunc("GET /sport/{code}/scoring-system", h.HandleGetSportScoringSystem)

		req := httptest.NewRequest(http.MethodGet, "/sport/basketball/scoring-system", nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Errorf("status = %d, want 404", rec.Code)
		}
	})

	t.Run("other service errors are 500", func(t *testing.T) {
		stub := &stubSportService{scoringErr: fmt.Errorf("invalid JSON")}
		h := &APIHandler{Service: stub}
		mux := http.NewServeMux()
		mux.HandleFunc("GET /sport/{code}/scoring-system", h.HandleGetSportScoringSystem)

		req := httptest.NewRequest(http.MethodGet, "/sport/basketball/scoring-system", nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Errorf("status = %d, want 500", rec.Code)
		}
	})
}

func TestHandleGetSportBasketballGames(t *testing.T) {
	chdirTempWithCatalog(t, mixedSportCatalog())

	t.Run("returns games for a basketball competition", func(t *testing.T) {
		stub := &stubSportService{games: &services.BasketballGamesResponse{CompetitionID: "NBA"}}
		h := &APIHandler{Service: stub}
		mux := http.NewServeMux()
		mux.HandleFunc("GET /sport/{code}/competition/{compId}/games", h.HandleGetSportBasketballGames)

		req := httptest.NewRequest(http.MethodGet, "/sport/basketball/competition/NBA/games", nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if stub.lastCompID != "NBA" {
			t.Errorf("compId passed to service = %q, want NBA", stub.lastCompID)
		}
	})

	t.Run("service errors are 500", func(t *testing.T) {
		stub := &stubSportService{gamesErr: errors.New("espn unreachable")}
		h := &APIHandler{Service: stub}
		mux := http.NewServeMux()
		mux.HandleFunc("GET /sport/{code}/competition/{compId}/games", h.HandleGetSportBasketballGames)

		req := httptest.NewRequest(http.MethodGet, "/sport/basketball/competition/NBA/games", nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Errorf("status = %d, want 500", rec.Code)
		}
	})

	t.Run("unregistered competition is 400 for basketball", func(t *testing.T) {
		stub := &stubSportService{}
		h := &APIHandler{Service: stub}
		mux := http.NewServeMux()
		mux.HandleFunc("GET /sport/{code}/competition/{compId}/games", h.HandleGetSportBasketballGames)

		req := httptest.NewRequest(http.MethodGet, "/sport/basketball/competition/WNBA/games", nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want 400", rec.Code)
		}
		if stub.lastCompID != "" {
			t.Errorf("service must not be called for unregistered competition, compId = %q", stub.lastCompID)
		}
	})
}
