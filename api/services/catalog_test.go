package services

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"predictball_api/models"
	"strings"
	"testing"
)

func readCatalogFile(t *testing.T) []models.CompetitionEntry {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("data", "competitions.json"))
	if err != nil {
		return nil
	}
	var entries []models.CompetitionEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		t.Fatalf("catalog file is not valid JSON: %v", err)
	}
	return entries
}

func TestAddBasketballCompetition_RegistersCatalogEntryAndLeague(t *testing.T) {
	svc, _ := newBasketballTestService(t, func(req *http.Request) *http.Response {
		return jsonResponse(http.StatusOK, `{}`)
	})

	err := svc.AddBasketballCompetition(context.Background(), "NBA", "National Basketball Association", "nba")
	if err != nil {
		t.Fatalf("AddBasketballCompetition failed: %v", err)
	}

	entries := readCatalogFile(t)
	if len(entries) != 1 {
		t.Fatalf("catalog entries = %d, want 1", len(entries))
	}
	e := entries[0]
	if e.ID != "NBA" || e.Sport != models.SportBasketball || e.Name != "National Basketball Association" {
		t.Errorf("unexpected catalog entry: %+v", e)
	}
	if e.Source.Type != "espn" || e.Source.Slug != "nba" {
		t.Errorf("unexpected catalog source: %+v", e.Source)
	}

	if _, err := os.Stat(filepath.Join("data", "competitions", "NBA", "leagues", "0.json")); err != nil {
		t.Errorf("global league file not created on registration: %v", err)
	}

	entries, err = svc.GetCompetitionsForSport(context.Background(), models.SportBasketball)
	if err != nil {
		t.Fatalf("GetCompetitionsForSport failed: %v", err)
	}
	if len(entries) != 1 || entries[0].ID != "NBA" || entries[0].Name != "National Basketball Association" || entries[0].Source.Slug != "nba" {
		t.Errorf("GetCompetitionsForSport = %+v, want the registered NBA league", entries)
	}
}

func TestValidateCompetitionID(t *testing.T) {
	valid := []string{
		"NBA",
		"WNBA",
		"PL",
		"2001",
		"mens_college",
		"A-B-1",
		strings.Repeat("a", 64),
	}
	for _, id := range valid {
		if err := ValidateCompetitionID(id); err != nil {
			t.Errorf("ValidateCompetitionID(%q) = %v, want nil", id, err)
		}
	}

	invalid := []string{
		"",
		"   ",
		"../evil",
		"league/sub",
		`back\slash`,
		"NBA ",
		" NBA",
		"NBA!",
		"a\x00b",
		strings.Repeat("a", 65),
	}
	for _, id := range invalid {
		if err := ValidateCompetitionID(id); !errors.Is(err, ErrInvalidCompetitionID) {
			t.Errorf("ValidateCompetitionID(%q) = %v, want ErrInvalidCompetitionID", id, err)
		}
	}
}

func TestAddBasketballCompetition_RejectsUnsafeID(t *testing.T) {
	svc, _ := newBasketballTestService(t, func(req *http.Request) *http.Response {
		t.Error("no upstream request should be made for an unsafe competition id")
		return jsonResponse(http.StatusOK, `{}`)
	})

	for _, id := range []string{"../evil", "league/sub", `back\slash`, strings.Repeat("x", 65)} {
		err := svc.AddBasketballCompetition(context.Background(), id, "Name", "slug")
		if !errors.Is(err, ErrInvalidCompetitionID) {
			t.Errorf("AddBasketballCompetition(%q) = %v, want ErrInvalidCompetitionID", id, err)
		}
	}

	if entries := readCatalogFile(t); len(entries) != 0 {
		t.Errorf("catalog must remain empty after rejected registrations, got %+v", entries)
	}
	if _, err := os.Stat(filepath.Join("data", "competitions")); !os.IsNotExist(err) {
		t.Errorf("no competition directories should be created for unsafe ids, stat err = %v", err)
	}
}

func TestAddBasketballCompetition_DuplicateIsIdempotent(t *testing.T) {
	svc, _ := newBasketballTestService(t, func(req *http.Request) *http.Response {
		return jsonResponse(http.StatusOK, `{}`)
	})
	ctx := context.Background()

	if err := svc.AddBasketballCompetition(ctx, "NBA", "NBA", "nba"); err != nil {
		t.Fatal(err)
	}
	if err := svc.AddBasketballCompetition(ctx, "NBA", "NBA", "nba"); err != nil {
		t.Fatalf("re-registering the same competition must be idempotent: %v", err)
	}

	entries := readCatalogFile(t)
	if len(entries) != 1 {
		t.Errorf("catalog entries = %d after duplicate registration, want 1", len(entries))
	}
}

func TestAddBasketballCompetition_DefaultsNameAndSlug(t *testing.T) {
	svc, _ := newBasketballTestService(t, func(req *http.Request) *http.Response {
		return jsonResponse(http.StatusOK, `{}`)
	})

	err := svc.AddBasketballCompetition(context.Background(), "NBA", "", "")
	if err != nil {
		t.Fatal(err)
	}

	entries := readCatalogFile(t)
	if len(entries) != 1 {
		t.Fatalf("catalog entries = %d, want 1", len(entries))
	}
	if entries[0].Name != "NBA" {
		t.Errorf("default name = %q, want NBA", entries[0].Name)
	}
	if entries[0].Source.Slug != "nba" {
		t.Errorf("default slug = %q, want nba", entries[0].Source.Slug)
	}
}

func TestDeleteCompetition_RemovesCatalogEntry(t *testing.T) {
	svc, _ := newBasketballTestService(t, func(req *http.Request) *http.Response {
		return jsonResponse(http.StatusOK, `{}`)
	})
	ctx := context.Background()

	if err := svc.AddBasketballCompetition(ctx, "NBA", "NBA", "nba"); err != nil {
		t.Fatal(err)
	}
	if err := svc.DeleteCompetition(ctx, "NBA"); err != nil {
		t.Fatalf("DeleteCompetition failed: %v", err)
	}

	entries := readCatalogFile(t)
	if len(entries) != 0 {
		t.Errorf("catalog entries = %d after deletion, want 0: %+v", len(entries), entries)
	}
}

func TestAddCompetition_StampsFootballCatalogEntry(t *testing.T) {
	svc, _ := newBasketballTestService(t, func(req *http.Request) *http.Response {
		path := req.URL.Path
		switch {
		case strings.HasSuffix(path, "/matches"):
			return jsonResponse(http.StatusOK, `{"count":0,"matches":[]}`)
		default:
			return jsonResponse(http.StatusOK, `{"id":2001,"code":"DSA","name":"Bundesliga","currentSeason":{"id":2026,"startDate":"2026-08-21"},"seasons":[]}`)
		}
	})

	comp, err := svc.AddCompetition(context.Background(), "2001")
	if err != nil {
		t.Fatalf("AddCompetition failed: %v", err)
	}
	if comp == nil || comp.Code != "DSA" {
		t.Fatalf("unexpected competition returned: %+v", comp)
	}

	entries := readCatalogFile(t)
	if len(entries) != 1 {
		t.Fatalf("catalog entries = %d, want 1", len(entries))
	}
	e := entries[0]
	if e.ID != "2001" || e.Code != "DSA" || e.Name != "Bundesliga" || e.Sport != models.SportFootball {
		t.Errorf("unexpected catalog entry: %+v", e)
	}
	if e.Source.Type != "football-data" {
		t.Errorf("unexpected catalog source: %+v", e.Source)
	}
}
