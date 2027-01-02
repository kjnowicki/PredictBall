package services

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"predictball_api/models"
	"predictball_api/models/basketball"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// espnStubTransport intercepts ESPN requests without touching the network.
// espnBaseURL is a const, so a httptest.Server URL cannot be injected;
// the RoundTripper is the seam.
type espnStubTransport struct {
	mu       sync.Mutex
	requests []string
	handler  func(req *http.Request) *http.Response
}

func (t *espnStubTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	t.mu.Lock()
	t.requests = append(t.requests, req.URL.Query().Get("dates"))
	t.mu.Unlock()
	return t.handler(req), nil
}

func (t *espnStubTransport) requestedDates() []string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return append([]string(nil), t.requests...)
}

func jsonBodyResponse(status int, payload basketball.Scoreboard) *http.Response {
	b, _ := json.Marshal(payload)
	return &http.Response{
		StatusCode: status,
		Body:       io.NopCloser(bytes.NewReader(b)),
		Header:     make(http.Header),
	}
}

// newBasketballTestService chdirs into a temp dir so cache/data writes stay
// isolated, and returns a service whose HTTPClient uses the stub transport.
func newBasketballTestService(t *testing.T, handler func(req *http.Request) *http.Response) (*PredictballAPIService, *espnStubTransport) {
	t.Helper()
	origWd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(origWd) })

	stub := &espnStubTransport{handler: handler}
	svc := NewFootballAPIService("dummy_token")
	svc.HTTPClient = &http.Client{Transport: stub}
	return svc, stub
}

func espnScoreboardBody(events ...basketball.Event) basketball.Scoreboard {
	return basketball.Scoreboard{Events: events}
}

// registerNBATestLeague registers NBA in the unified catalog of the
// chdir'd test service. Basketball competitions are no longer in code, so
// every test that resolves "NBA" must register it first.
func registerNBATestLeague(t *testing.T, svc *PredictballAPIService) {
	t.Helper()
	if err := svc.AddBasketballCompetition(context.Background(), "NBA", "NBA", "nba"); err != nil {
		t.Fatalf("failed to register test NBA league: %v", err)
	}
}

func TestFetchESPNScoreboard_FetchesDayByDayAndMerges(t *testing.T) {
	// Window covers ET days 2026-12-10 through 2026-12-12.
	from := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)

	svc, stub := newBasketballTestService(t, func(req *http.Request) *http.Response {
		day := req.URL.Query().Get("dates")
		eventID, err := strconv.Atoi(day)
		if err != nil {
			return jsonBodyResponse(http.StatusBadRequest, basketball.Scoreboard{})
		}
		date := day[:4] + "-" + day[4:6] + "-" + day[6:] + "T01:00Z"
		return jsonBodyResponse(http.StatusOK, espnScoreboardBody(
			espnFixtureEvent("post", fmt.Sprintf("%d", eventID), date, "14", "13", "110", "102"),
		))
	})

	league := &BasketballLeague{ID: "NBA", Name: "NBA", Sport: "nba"}
	scoreboard, err := svc.fetchESPNScoreboard(context.Background(), league, from, to)
	if err != nil {
		t.Fatal(err)
	}

	dates := stub.requestedDates()
	if len(dates) != 3 {
		t.Fatalf("expected 3 per-day requests, got %d: %v", len(dates), dates)
	}
	for _, d := range dates {
		if len(d) != 8 {
			t.Errorf("ESPN rejects dates=A-B ranges; expected single YYYYMMDD day, got %q", d)
		}
	}

	if len(scoreboard.Events) != 3 {
		t.Errorf("expected 3 merged events, got %d", len(scoreboard.Events))
	}
}

func TestFetchESPNScoreboard_CacheTTL(t *testing.T) {
	tests := []struct {
		name     string
		state    string
		wantTTL  time.Duration
		tolerance time.Duration
	}{
		{name: "settled games cache for 30 minutes", state: "post", wantTTL: 30 * time.Minute, tolerance: time.Minute},
		{name: "live game shortens cache to 2 minutes", state: "in", wantTTL: 2 * time.Minute, tolerance: time.Minute},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc, _ := newBasketballTestService(t, func(req *http.Request) *http.Response {
				return jsonBodyResponse(http.StatusOK, espnScoreboardBody(
					espnFixtureEvent(tc.state, "401772891", "2026-12-12T01:00Z", "14", "13", "110", "102"),
				))
			})

			league := &BasketballLeague{ID: "NBA", Name: "NBA", Sport: "nba"}
			_, err := svc.fetchESPNScoreboard(context.Background(), league,
				time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC),
				time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC))
			if err != nil {
				t.Fatal(err)
			}

			files, _ := filepath.Glob(filepath.Join("cache", "basketball", "NBA_*.json"))
			if len(files) != 1 {
				t.Fatalf("expected 1 cache file, got %d", len(files))
			}
			base := strings.TrimSuffix(filepath.Base(files[0]), ".json")
			expUnix, err := strconv.ParseInt(base[strings.LastIndex(base, "_")+1:], 10, 64)
			if err != nil {
				t.Fatalf("cache filename has no expiry suffix: %s", base)
			}
			delta := time.Until(time.Unix(expUnix, 0))
			if delta < tc.wantTTL-tc.tolerance || delta > tc.wantTTL+tc.tolerance {
				t.Errorf("cache TTL = %v, want ~%v", delta.Round(time.Second), tc.wantTTL)
			}
		})
	}
}


func TestGetBasketballSchedule_MergesIntoCumulativeCache(t *testing.T) {
	oldGame := models.Match{
		ID:          1,
		StartTime:   time.Now().Add(-48 * time.Hour),
		Status:      models.StatusFinished,
		HomeTeamID:  14,
		AwayTeamID:  13,
		MatchDetails: models.MatchDetails{HomeScore: 100, AwayScore: 90},
	}
	svc, _ := newBasketballTestService(t, func(req *http.Request) *http.Response {
		return jsonBodyResponse(http.StatusOK, espnScoreboardBody(
			// Same game as the cached one, with the final score.
			espnFixtureEvent("post", "1", time.Now().Add(-48*time.Hour).Format(time.RFC3339), "14", "13", "110", "102"),
			// A brand new upcoming game.
			espnFixtureEvent("pre", "2", time.Now().Add(3*time.Hour).Format(time.RFC3339), "16", "15", "0", "0"),
		))
	})

	cacheBase := filepath.Join("cache", "schedules", "NBA_basketball")
	writeCache(svc, cacheBase, []models.Match{oldGame}, time.Hour)

	league := &BasketballLeague{ID: "NBA", Name: "NBA", Sport: "nba"}
	schedule, err := svc.getBasketballSchedule(context.Background(), league)
	if err != nil {
		t.Fatal(err)
	}

	if len(schedule) != 2 {
		t.Fatalf("expected 2 merged matches, got %d", len(schedule))
	}
	if schedule[0].StartTime.After(schedule[1].StartTime) {
		t.Error("schedule should be sorted by start time")
	}

	byID := make(map[int]models.Match)
	for _, m := range schedule {
		byID[m.ID] = m
	}
	updated, ok := byID[1]
	if !ok {
		t.Fatal("cached game 1 was dropped during merge")
	}
	if updated.MatchDetails.HomeScore != 110 || updated.MatchDetails.AwayScore != 102 {
		t.Errorf("cached game should be refreshed from ESPN: got %d-%d, want 110-102",
			updated.MatchDetails.HomeScore, updated.MatchDetails.AwayScore)
	}
	if _, ok := byID[2]; !ok {
		t.Error("new game 2 missing from merged schedule")
	}
}

func TestGetBasketballSchedule_FallsBackToCacheOnError(t *testing.T) {
	cached := []models.Match{{
		ID:         1,
		StartTime:  time.Now().Add(-48 * time.Hour),
		Status:     models.StatusFinished,
		HomeTeamID: 14,
		AwayTeamID: 13,
	}}
	failHandler := func(req *http.Request) *http.Response {
		return &http.Response{StatusCode: http.StatusBadRequest, Body: http.NoBody, Header: make(http.Header)}
	}
	svc, _ := newBasketballTestService(t, failHandler)

	cacheBase := filepath.Join("cache", "schedules", "NBA_basketball")
	writeCache(svc, cacheBase, cached, time.Hour)

	league := &BasketballLeague{ID: "NBA", Name: "NBA", Sport: "nba"}
	schedule, err := svc.getBasketballSchedule(context.Background(), league)
	if err != nil {
		t.Fatalf("expected cached schedule on fetch error, got: %v", err)
	}
	if len(schedule) != 1 || schedule[0].ID != 1 {
		t.Errorf("expected cached match 1, got %+v", schedule)
	}
}

// GetBasketballGames used to fetch the -7d..+7d schedule window and then a
// separate -1d..+3d window just for team metadata. Team info must now come
// from the schedule fetch itself: exactly one window's worth of per-day
// requests, with real team names in the response.
func TestGetBasketballGames_TeamMetadataFromSingleFetch(t *testing.T) {
	gameTime := time.Now().Add(3 * time.Hour)
	svc, stub := newBasketballTestService(t, func(req *http.Request) *http.Response {
		return jsonBodyResponse(http.StatusOK, espnScoreboardBody(
			espnFixtureEvent("pre", "42", gameTime.Format(time.RFC3339), "14", "13", "0", "0"),
		))
	})
	registerNBATestLeague(t, svc)

	resp, err := svc.GetBasketballGames(context.Background(), "NBA")
	if err != nil {
		t.Fatal(err)
	}

	// -7d..+7d window = 15 per-day requests; a second metadata fetch would
	// add 5 more.
	if dates := stub.requestedDates(); len(dates) != 15 {
		t.Errorf("expected 15 per-day requests for a single window, got %d: %v", len(dates), dates)
	}

	if len(resp.GameDays) != 1 || len(resp.GameDays[0].Games) != 1 {
		t.Fatalf("expected 1 game day with 1 game, got %+v", resp.GameDays)
	}
	game := resp.GameDays[0].Games[0]
	if game.HomeTeam.ID != 14 || game.HomeTeam.Name != "Boston Celtics" {
		t.Errorf("home team = %+v, want ID 14 Celtics from the schedule fetch", game.HomeTeam)
	}
	if game.AwayTeam.ID != 13 || game.AwayTeam.Name != "Los Angeles Lakers" {
		t.Errorf("away team = %+v, want ID 13 Lakers from the schedule fetch", game.AwayTeam)
	}
}

func TestGetBasketballMatch_UnknownIDReturnsError(t *testing.T) {
	svc, _ := newBasketballTestService(t, func(req *http.Request) *http.Response {
		return jsonBodyResponse(http.StatusOK, espnScoreboardBody(
			espnFixtureEvent("pre", "1", time.Now().Add(3*time.Hour).Format(time.RFC3339), "14", "13", "0", "0"),
		))
	})
	league := &BasketballLeague{ID: "NBA", Name: "NBA", Sport: "nba"}

	// Prime the cumulative schedule cache with a single known match.
	writeCache(svc, filepath.Join("cache", "schedules", "NBA_basketball"), []models.Match{{
		ID:         1,
		StartTime:  time.Now().Add(3 * time.Hour),
		Status:     models.StatusScheduled,
		HomeTeamID: 14,
		AwayTeamID: 13,
	}}, time.Hour)

	found, err := svc.getBasketballMatch(context.Background(), league, "1")
	if err != nil {
		t.Fatalf("known match should resolve from the schedule cache: %v", err)
	}
	if found.ID != 1 {
		t.Errorf("found match ID = %d, want 1", found.ID)
	}

	// Unknown ids must error instead of returning a synthetic placeholder.
	_, err = svc.getBasketballMatch(context.Background(), league, "999")
	if err == nil {
		t.Fatal("expected an error for a match id absent from the schedule")
	}
	if !errors.Is(err, ErrMatchNotFound) {
		t.Errorf("error = %v, want ErrMatchNotFound", err)
	}
}

func TestFetchESPNScoreboard_FallsBackToExpiredCacheOnError(t *testing.T) {
	league := &BasketballLeague{ID: "NBA", Name: "NBA", Sport: "nba"}
	from := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	to := from

	failHandler := func(req *http.Request) *http.Response {
		return &http.Response{StatusCode: http.StatusBadRequest, Body: http.NoBody, Header: make(http.Header)}
	}
	okHandler := func(req *http.Request) *http.Response {
		return jsonBodyResponse(http.StatusOK, espnScoreboardBody(
			espnFixtureEvent("post", "401772891", "2026-12-12T01:00Z", "14", "13", "110", "102"),
		))
	}

	t.Run("error without cache", func(t *testing.T) {
		svc, _ := newBasketballTestService(t, failHandler)
		if _, err := svc.fetchESPNScoreboard(context.Background(), league, from, to); err == nil {
			t.Fatal("expected error when ESPN fails and no cache exists")
		}
	})

	t.Run("error with expired cache returns cached data", func(t *testing.T) {
		svc, _ := newBasketballTestService(t, okHandler)
		if _, err := svc.fetchESPNScoreboard(context.Background(), league, from, to); err != nil {
			t.Fatal(err)
		}

		// Age the cache file so readCache rejects it but readCacheAny accepts it.
		files, _ := filepath.Glob(filepath.Join("cache", "basketball", "NBA_*.json"))
		if len(files) != 1 {
			t.Fatalf("expected 1 cache file, got %d", len(files))
		}
		content, err := os.ReadFile(files[0])
		if err != nil {
			t.Fatal(err)
		}
		dir, name := filepath.Split(files[0])
		// Cache files are named <base>_<expiryUnix>.json; swap in a past expiry.
		base := strings.TrimSuffix(name, ".json")
		base = base[:strings.LastIndex(base, "_")]
		staleName := fmt.Sprintf("%s_%d.json", base, time.Now().Add(-time.Hour).Unix())
		if err := os.WriteFile(filepath.Join(dir, staleName), content, 0644); err != nil {
			t.Fatal(err)
		}
		if err := os.Remove(files[0]); err != nil {
			t.Fatal(err)
		}

		svc.HTTPClient = &http.Client{Transport: &espnStubTransport{handler: failHandler}}
		scoreboard, err := svc.fetchESPNScoreboard(context.Background(), league, from, to)
		if err != nil {
			t.Fatalf("expected expired-cache fallback, got error: %v", err)
		}
		if len(scoreboard.Events) != 1 || scoreboard.Events[0].ID != "401772891" {
			t.Errorf("expected cached event 401772891, got %+v", scoreboard.Events)
		}
	})
}

func TestParseESPNTime(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		wantOK   bool
		wantTime time.Time
	}{
		{
			name:     "full RFC3339 with seconds",
			input:    "2026-12-12T01:00:00Z",
			wantOK:   true,
			wantTime: time.Date(2026, 12, 12, 1, 0, 0, 0, time.UTC),
		},
		{
			// ESPN emits seconds-less dates; strict RFC3339 parsing silently
			// dropped every game because of this (live incident 2026-12-12).
			name:     "seconds-less Zulu date",
			input:    "2026-12-12T01:00Z",
			wantOK:   true,
			wantTime: time.Date(2026, 12, 12, 1, 0, 0, 0, time.UTC),
		},
		{
			name:     "seconds-less with numeric offset",
			input:    "2026-12-12T01:00+01:00",
			wantOK:   true,
			wantTime: time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC),
		},
		{
			name:   "garbage date rejected",
			input:  "espn-ball",
			wantOK: false,
		},
		{
			name:   "empty date rejected",
			input:  "",
			wantOK: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := parseESPNTime(tc.input)
			if ok != tc.wantOK {
				t.Fatalf("parseESPNTime(%q) ok = %v, want %v", tc.input, ok, tc.wantOK)
			}
			if ok && !got.Equal(tc.wantTime) {
				t.Errorf("parseESPNTime(%q) = %v, want %v", tc.input, got.UTC(), tc.wantTime.UTC())
			}
		})
	}
}

func espnFixtureEvent(state, eventID, date string, homeID, awayID, homeScore, awayScore string) basketball.Event {
	return basketball.Event{
		ID:   eventID,
		Date: date,
		Status: basketball.EventStatus{
			Type: basketball.StatusType{State: state},
		},
		Competitions: []basketball.EventCompetition{
			{
				Competitors: []basketball.Competitor{
					{
						HomeAway: "home",
						Score:    homeScore,
						Team:     basketball.CompetitorTeam{ID: homeID, DisplayName: "Boston Celtics", ShortDisplayName: "Celtics", Abbreviation: "BOS"},
					},
					{
						HomeAway: "away",
						Score:    awayScore,
						Team:     basketball.CompetitorTeam{ID: awayID, DisplayName: "Los Angeles Lakers", ShortDisplayName: "Lakers", Abbreviation: "LAL"},
					},
				},
			},
		},
	}
}

func TestESPNEventToMatch_StatusAndScores(t *testing.T) {
	tests := []struct {
		state      string
		wantStatus models.MatchStatus
	}{
		{"pre", models.StatusScheduled},
		{"in", models.StatusLive},
		{"post", models.StatusFinished},
	}

	for _, tc := range tests {
		e := espnFixtureEvent(tc.state, "401772891", "2026-12-12T01:00Z", "14", "13", "110", "102")
		m, ok := espnEventToMatch(e)
		if !ok {
			t.Fatalf("state %q: expected event to convert", tc.state)
		}
		if m.Status != tc.wantStatus {
			t.Errorf("state %q: status = %q, want %q", tc.state, m.Status, tc.wantStatus)
		}
		if m.ID != 401772891 {
			t.Errorf("event ID = %d, want 401772891", m.ID)
		}
		if m.HomeTeamID != 14 || m.AwayTeamID != 13 {
			t.Errorf("team IDs = home %d away %d, want home 14 away 13", m.HomeTeamID, m.AwayTeamID)
		}
		if m.MatchDetails.HomeScore != 110 || m.MatchDetails.AwayScore != 102 {
			t.Errorf("final scores = %d-%d, want 110-102", m.MatchDetails.HomeScore, m.MatchDetails.AwayScore)
		}
		if m.MatchDetails.LiveHomeScore != 110 || m.MatchDetails.LiveAwayScore != 102 {
			t.Errorf("live scores = %d-%d, want 110-102", m.MatchDetails.LiveHomeScore, m.MatchDetails.LiveAwayScore)
		}
		// Basketball matches now carry matchday/stage to match the football
		// data model (seasons, matchdays). Matchday is the day of month (ET).
		if m.Matchday == 0 || m.Stage != "REGULAR_SEASON" {
			t.Errorf("basketball match should have Matchday>0 Stage=\"REGULAR_SEASON\", got %d %q", m.Matchday, m.Stage)
		}
	}
}

func TestESPNEventToMatch_MalformedEventsDropped(t *testing.T) {
	t.Run("missing away competitor", func(t *testing.T) {
		e := espnFixtureEvent("post", "1", "2026-12-12T01:00Z", "14", "13", "110", "102")
		e.Competitions[0].Competitors = e.Competitions[0].Competitors[:1]
		if _, ok := espnEventToMatch(e); ok {
			t.Error("event without away team should be dropped")
		}
	})

	t.Run("unparseable date", func(t *testing.T) {
		e := espnFixtureEvent("post", "1", "tomorrow-ish", "14", "13", "110", "102")
		if _, ok := espnEventToMatch(e); ok {
			t.Error("event with unparseable date should be dropped")
		}
	})

	t.Run("non-numeric event ID", func(t *testing.T) {
		e := espnFixtureEvent("post", "not-a-number", "2026-12-12T01:00Z", "14", "13", "110", "102")
		if _, ok := espnEventToMatch(e); ok {
			t.Error("event with non-numeric ID should be dropped")
		}
	})
}

func TestGameDayKey_SameDayDifferentZones(t *testing.T) {
	// Noon and 13:00 UTC fall on the same calendar day in UTC and in any
	// western hemisphere zone, so this holds regardless of tzdata availability.
	a := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	b := time.Date(2026, 12, 13, 13, 0, 0, 0, time.UTC)
	if gameDayKey(a) != gameDayKey(b) {
		t.Errorf("expected same game day, got %q and %q", gameDayKey(a), gameDayKey(b))
	}
}

func TestGameDayKey_MidnightSpanningGamesShareDay(t *testing.T) {
	et, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skip("America/New_York tzdata unavailable; game-day grouping untestable")
	}
	_ = et

	// 22:00 UTC Dec 12 = 17:00 ET Dec 12; 00:30 UTC Dec 13 = 19:30 ET Dec 12.
	// Different UTC calendar days, same US Eastern game day.
	evening := time.Date(2026, 12, 12, 22, 0, 0, 0, time.UTC)
	earlyMorning := time.Date(2026, 12, 13, 0, 30, 0, 0, time.UTC)

	if gameDayKey(evening) != "2026-12-12" {
		t.Errorf("evening game day = %q, want 2026-12-12", gameDayKey(evening))
	}
	if gameDayKey(earlyMorning) != gameDayKey(evening) {
		t.Errorf("midnight-spanning games should share a game day: %q vs %q",
			gameDayKey(evening), gameDayKey(earlyMorning))
	}
}

func TestESPNTeamFromEvent(t *testing.T) {
	e := espnFixtureEvent("pre", "1", "2026-12-12T01:00Z", "14", "13", "0", "0")

	home, ok := espnTeamFromEvent(e, true)
	if !ok {
		t.Fatal("expected home team")
	}
	if home.ID != 14 || home.Name != "Boston Celtics" || home.Abbreviation != "BOS" {
		t.Errorf("home team = %+v, want ID 14 Celtics BOS", home)
	}

	away, ok := espnTeamFromEvent(e, false)
	if !ok {
		t.Fatal("expected away team")
	}
	if away.ID != 13 || away.Name != "Los Angeles Lakers" {
		t.Errorf("away team = %+v, want ID 13 Lakers", away)
	}

	t.Run("missing side", func(t *testing.T) {
		e.Competitions[0].Competitors = e.Competitions[0].Competitors[:1] // home only
		if _, ok := espnTeamFromEvent(e, false); ok {
			t.Error("expected failure when away competitor is absent")
		}
	})

	t.Run("zero team ID", func(t *testing.T) {
		e := espnFixtureEvent("pre", "1", "2026-12-12T01:00Z", "0", "13", "0", "0")
		if _, ok := espnTeamFromEvent(e, true); ok {
			t.Error("expected failure for non-numeric team ID")
		}
	})
}
