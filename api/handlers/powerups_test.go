package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"predictball_api/models"
	"predictball_api/services"
)

// stubPowerupsService records whether the power-up service methods run, so
// gating tests can assert the service is never touched for unsupported sports.
type stubPowerupsService struct {
	services.APIService
	getCalls int
	putCalls int
}

func (s *stubPowerupsService) GetPowerups(ctx context.Context, userID string, compID string) (*models.PowerupsData, error) {
	s.getCalls++
	return &models.PowerupsData{
		Season:    "2025",
		Matchdays: []models.MatchdayPowerups{{MatchdayNumber: 1, TripleScoreMatchId: 5}},
	}, nil
}

func (s *stubPowerupsService) PutPowerups(ctx context.Context, userID string, compID string, data models.PowerupsData) (*models.PowerupsData, error) {
	s.putCalls++
	return &data, nil
}

// chdirTempWithCatalog moves to a temp dir and seeds the competition catalog
// so sport resolution (SportForCode) sees the given entries.
func chdirTempWithCatalog(t *testing.T, entries []models.CompetitionEntry) {
	t.Helper()
	origWd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(origWd) })

	data, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll("data", 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join("data", "competitions.json"), data, 0644); err != nil {
		t.Fatal(err)
	}
}

func nbaCatalogEntry() models.CompetitionEntry {
	return models.CompetitionEntry{
		ID:    "NBA",
		Name:  "National Basketball Association",
		Sport: models.SportBasketball,
		Source: models.CompetitionSource{Type: "espn", Slug: "nba"},
	}
}

// powerupsMux routes power-up requests the same way RegisterRoutes does, so
// path values (id, compId) resolve before the handler runs.
func powerupsMux(h *APIHandler) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /user/{id}/competition/{compId}/powerups", h.HandleGetPowerups)
	mux.HandleFunc("PUT /user/{id}/competition/{compId}/powerups", h.HandlePutPowerups)
	return mux
}

func powerupsRequest(method string, path string, body string) *http.Request {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req = req.WithContext(context.WithValue(req.Context(), userIDKey, "1"))
	req.Header.Set("Content-Type", "application/json")
	return req
}

func TestHandleGetPowerups_UnsupportedSportReturnsEmpty(t *testing.T) {
	chdirTempWithCatalog(t, []models.CompetitionEntry{nbaCatalogEntry()})
	stub := &stubPowerupsService{}
	h := &APIHandler{Service: stub}

	rec := httptest.NewRecorder()
	powerupsMux(h).ServeHTTP(rec, powerupsRequest(http.MethodGet, "/user/1/competition/NBA/powerups", ""))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body: %s)", rec.Code, rec.Body.String())
	}
	var data models.PowerupsData
	if err := json.Unmarshal(rec.Body.Bytes(), &data); err != nil {
		t.Fatal(err)
	}
	if len(data.Matchdays) != 0 {
		t.Errorf("powerups for basketball = %+v, want empty", data)
	}
	if stub.getCalls != 0 {
		t.Errorf("service GetPowerups called %d times, want 0 (gated before service)", stub.getCalls)
	}
}

func TestHandlePutPowerups_UnsupportedSportRejected(t *testing.T) {
	chdirTempWithCatalog(t, []models.CompetitionEntry{nbaCatalogEntry()})
	stub := &stubPowerupsService{}
	h := &APIHandler{Service: stub}

	rec := httptest.NewRecorder()
	powerupsMux(h).ServeHTTP(rec, powerupsRequest(http.MethodPut, "/user/1/competition/NBA/powerups", `{"season":"2025","matchdays":[{"matchdayNumber":1,"tripleScoreMatchId":5}]}`))

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400 (body: %s)", rec.Code, rec.Body.String())
	}
	if stub.putCalls != 0 {
		t.Errorf("service PutPowerups called %d times, want 0 (gated before service)", stub.putCalls)
	}
}

func TestHandleGetPowerups_FootballUnchanged(t *testing.T) {
	chdirTempWithCatalog(t, nil)
	stub := &stubPowerupsService{}
	h := &APIHandler{Service: stub}

	rec := httptest.NewRecorder()
	powerupsMux(h).ServeHTTP(rec, powerupsRequest(http.MethodGet, "/user/1/competition/2001/powerups", ""))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body: %s)", rec.Code, rec.Body.String())
	}
	if stub.getCalls != 1 {
		t.Errorf("service GetPowerups called %d times, want 1 for football", stub.getCalls)
	}
	var data models.PowerupsData
	if err := json.Unmarshal(rec.Body.Bytes(), &data); err != nil {
		t.Fatal(err)
	}
	if len(data.Matchdays) != 1 {
		t.Errorf("football powerups = %+v, want the service data passed through", data)
	}
}

func TestHandlePutPowerups_FootballUnchanged(t *testing.T) {
	chdirTempWithCatalog(t, nil)
	stub := &stubPowerupsService{}
	h := &APIHandler{Service: stub}

	rec := httptest.NewRecorder()
	powerupsMux(h).ServeHTTP(rec, powerupsRequest(http.MethodPut, "/user/1/competition/2001/powerups", `{"season":"2025","matchdays":[]}`))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body: %s)", rec.Code, rec.Body.String())
	}
	if stub.putCalls != 1 {
		t.Errorf("service PutPowerups called %d times, want 1 for football", stub.putCalls)
	}
}
