package services

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"predictball_api/models"
)

func jsonResponse(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Body:       io.NopCloser(strings.NewReader(body)),
		Header:     make(http.Header),
	}
}

func TestSportForCode_ResolvesRegisteredBasketballCompetitions(t *testing.T) {
	svc, _ := newBasketballTestService(t, func(req *http.Request) *http.Response {
		return jsonResponse(http.StatusOK, `{}`)
	})
	registerNBATestLeague(t, svc)

	for _, code := range []string{"NBA", "nba", "Nba"} {
		if got := SportForCode(code); got != models.SportBasketball {
			t.Errorf("SportForCode(%q) = %q, want %q", code, got, models.SportBasketball)
		}
	}
	if got := SportForCode("EuroLeague"); got != models.SportFootball {
		t.Errorf("SportForCode(unregistered) = %q, want football fallback", got)
	}
}

func TestSportForCode_DefaultsToFootball(t *testing.T) {
	for _, code := range []string{"2001", "PL", "CL"} {
		if got := SportForCode(code); got != models.SportFootball {
			t.Errorf("SportForCode(%q) = %q, want %q", code, got, models.SportFootball)
		}
	}
}

func TestRegisteredSports_ContainsFootballAndBasketball(t *testing.T) {
	codes := RegisteredSportCodes()
	hasFootball, hasBasketball := false, false
	for _, c := range codes {
		switch c {
		case models.SportFootball:
			hasFootball = true
		case models.SportBasketball:
			hasBasketball = true
		}
	}
	if !hasFootball || !hasBasketball {
		t.Errorf("RegisteredSportCodes() = %v, want it to contain both football and basketball", codes)
	}
}

func TestSportProvider_PowerupsCapability(t *testing.T) {
	svc, _ := newBasketballTestService(t, func(req *http.Request) *http.Response {
		return jsonResponse(http.StatusOK, `{}`)
	})
	registerNBATestLeague(t, svc)

	if !SportProviderFor("2001").SupportsPowerups() {
		t.Error("football must support power-ups")
	}
	if SportProviderFor("NBA").SupportsPowerups() {
		t.Error("basketball must not support power-ups")
	}
}

func TestGetMatch_BasketballMatchCarriesSportField(t *testing.T) {
	svc, _ := newBasketballTestService(t, func(req *http.Request) *http.Response {
		event := espnFixtureEvent("pre", "401", "2026-12-13T18:00Z", "2", "14", "0", "0")
		return jsonBodyResponse(http.StatusOK, espnScoreboardBody(event))
	})
	registerNBATestLeague(t, svc)

	match, err := svc.GetMatch(context.Background(), "NBA", "401")
	if err != nil {
		t.Fatalf("GetMatch(NBA) failed: %v", err)
	}
	if match.Sport != models.SportBasketball {
		t.Errorf("basketball match sport = %q, want %q", match.Sport, models.SportBasketball)
	}
}

func TestGetMatch_FootballMatchCarriesSportField(t *testing.T) {
	svc, _ := newBasketballTestService(t, func(req *http.Request) *http.Response {
		if strings.Contains(req.URL.Path, "matches/") {
			return jsonResponse(http.StatusOK, `{"id":2001,"utcDate":"2026-12-13T18:00:00Z","status":"FINISHED","matchday":16,"homeTeam":{"id":3},"awayTeam":{"id":7}}`)
		}
		return jsonResponse(http.StatusOK, `{"count":0,"competitions":[]}`)
	})

	match, err := svc.GetMatch(context.Background(), "2001", "2001")
	if err != nil {
		t.Fatalf("GetMatch(2001) failed: %v", err)
	}
	if match.Sport != models.SportFootball {
		t.Errorf("football match sport = %q, want %q", match.Sport, models.SportFootball)
	}
}
