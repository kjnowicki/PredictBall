package services

import (
	"context"
	"testing"

	"predictball_api/models"
)

// seedCatalog writes a mixed-sport catalog for GetCompetitionsForSport tests.
func seedMixedCatalog(t *testing.T) {
	t.Helper()
	chdirTempForScoring(t)
	entries := []models.CompetitionEntry{
		{ID: "NBA", Name: "National Basketball Association", Sport: models.SportBasketball, Source: models.CompetitionSource{Type: "espn", Slug: "nba"}},
		{ID: "2001", Code: "DSA", Name: "Bundesliga", Sport: models.SportFootball, Source: models.CompetitionSource{Type: "football-data"}},
		{ID: "2021", Code: "PL", Name: "Premier League", Sport: models.SportFootball, Source: models.CompetitionSource{Type: "football-data"}},
	}
	if err := writeCompetitionCatalog(entries); err != nil {
		t.Fatal(err)
	}
}

func TestGetCompetitionsForSport_FiltersBySport(t *testing.T) {
	seedMixedCatalog(t)
	svc := NewFootballAPIService("dummy_token")
	ctx := context.Background()

	t.Run("basketball returns only basketball entries", func(t *testing.T) {
		entries, err := svc.GetCompetitionsForSport(ctx, models.SportBasketball)
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) != 1 || entries[0].ID != "NBA" {
			t.Errorf("basketball competitions = %+v, want only NBA", entries)
		}
	})

	t.Run("football returns only football entries", func(t *testing.T) {
		entries, err := svc.GetCompetitionsForSport(ctx, models.SportFootball)
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) != 2 {
			t.Fatalf("football competitions = %+v, want 2 entries", entries)
		}
		for _, e := range entries {
			if e.Sport != models.SportFootball {
				t.Errorf("entry %+v leaks a non-football sport", e)
			}
		}
	})

	t.Run("unknown sport returns empty list, not an error", func(t *testing.T) {
		entries, err := svc.GetCompetitionsForSport(ctx, "tennis")
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) != 0 {
			t.Errorf("tennis competitions = %+v, want empty", entries)
		}
	})

	t.Run("sport argument is case-insensitive", func(t *testing.T) {
		entries, err := svc.GetCompetitionsForSport(ctx, "Basketball")
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) != 1 || entries[0].ID != "NBA" {
			t.Errorf("case-insensitive lookup = %+v, want only NBA", entries)
		}
	})
}

func TestGetCompetitionsForSport_MissingCatalogIsEmpty(t *testing.T) {
	chdirTempForScoring(t)
	svc := NewFootballAPIService("dummy_token")

	entries, err := svc.GetCompetitionsForSport(context.Background(), models.SportFootball)
	if err != nil {
		t.Fatalf("missing catalog must not error: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("entries = %+v, want empty", entries)
	}
}
