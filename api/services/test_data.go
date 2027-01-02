package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"predictball_api/models"
	footballdata "predictball_api/models/football-data"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	ErrTestInvalidInput = errors.New("invalid test data request")
	ErrTestNotFound     = errors.New("test data target not found")
	ErrTestDisabled     = errors.New("test data store is disabled")
)

var validTestMatchStatuses = map[string]bool{
	"SCHEDULED":     true,
	"TIMED":         true,
	"IN_PLAY":       true,
	"PAUSED":        true,
	"LIVE":          true,
	"FINISHED":      true,
	"POSTPONED":     true,
	"LINEUPS-READY": true,
	"SUSPENDED":     true,
	"CANCELLED":     true,
	"AWARDED":       true,
}

type TestDataService interface {
	UpsertTestMatches(ctx context.Context, req TestUpsertMatchesRequest) (*TestUpsertMatchesResponse, error)
	PatchTestMatch(ctx context.Context, matchID int, req TestPatchMatchRequest) (*TestPatchMatchResponse, error)
	RecalculateScoring(ctx context.Context, competitionCodes ...string) ([]string, error)
	ResetTestData(ctx context.Context, req TestResetRequest) (*TestResetResponse, error)
	SeedTestData(ctx context.Context, req TestSeedRequest) (*TestSeedResponse, error)
	GetTestDataState(ctx context.Context) (*TestDataState, error)
}

type TestMatchDetailsInput struct {
	HomeScore     *int                   `json:"homeScore,omitempty"`
	AwayScore     *int                   `json:"awayScore,omitempty"`
	LiveHomeScore *int                   `json:"liveHomeScore,omitempty"`
	LiveAwayScore *int                   `json:"liveAwayScore,omitempty"`
	Duration      *string                `json:"duration,omitempty"`
	Scorers       *[]models.Player       `json:"scorers,omitempty"`
	HomeLineup    *models.TeamSquad      `json:"homeLineup,omitempty"`
	HomeBench     *models.TeamSquad      `json:"homeBench,omitempty"`
	AwayLineup    *models.TeamSquad      `json:"awayLineup,omitempty"`
	AwayBench     *models.TeamSquad      `json:"awayBench,omitempty"`
	Substitutions *[]models.Substitution `json:"substitutions,omitempty"`
}

type TestMatchInput struct {
	ID                 int                    `json:"id"`
	CompetitionCode    string                 `json:"competitionCode,omitempty"`
	Season             string                 `json:"season,omitempty"`
	Matchday           *int                   `json:"matchday,omitempty"`
	Stage              *string                `json:"stage,omitempty"`
	HomeTeamID         *int                   `json:"homeTeamId,omitempty"`
	AwayTeamID         *int                   `json:"awayTeamId,omitempty"`
	StartTime          *string                `json:"startTime,omitempty"`
	StartOffsetSeconds *int                   `json:"startOffsetSeconds,omitempty"`
	StartOffsetMinutes *int                   `json:"startOffsetMinutes,omitempty"`
	StartOffsetHours   *int                   `json:"startOffsetHours,omitempty"`
	StartOffset        *string                `json:"startOffset,omitempty"`
	Status             *string                `json:"status,omitempty"`
	MatchDetails       *TestMatchDetailsInput `json:"matchDetails,omitempty"`
	IsMatchOfTheWeek   *bool                  `json:"isMatchOfTheWeek,omitempty"`
}

type TestUpsertMatchesRequest struct {
	CompetitionCode string           `json:"competitionCode,omitempty"`
	Season          string           `json:"season,omitempty"`
	CurrentMatchday *int             `json:"currentMatchday,omitempty"`
	Matches         []TestMatchInput `json:"matches,omitempty"`
	Match           *TestMatchInput  `json:"match,omitempty"`
	Recalculate     bool             `json:"recalculate,omitempty"`
}

type TestUpsertMatchesResponse struct {
	CompetitionID   string         `json:"competitionId"`
	CompetitionCode string         `json:"competitionCode"`
	Season          string         `json:"season"`
	CurrentMatchday *int           `json:"currentMatchday,omitempty"`
	Recalculated    bool           `json:"recalculated"`
	Matches         []models.Match `json:"matches"`
}

type TestPatchMatchRequest struct {
	CompetitionCode    string                 `json:"competitionCode,omitempty"`
	Season             string                 `json:"season,omitempty"`
	Matchday           *int                   `json:"matchday,omitempty"`
	Stage              *string                `json:"stage,omitempty"`
	HomeTeamID         *int                   `json:"homeTeamId,omitempty"`
	AwayTeamID         *int                   `json:"awayTeamId,omitempty"`
	StartTime          *string                `json:"startTime,omitempty"`
	StartOffsetSeconds *int                   `json:"startOffsetSeconds,omitempty"`
	StartOffsetMinutes *int                   `json:"startOffsetMinutes,omitempty"`
	StartOffsetHours   *int                   `json:"startOffsetHours,omitempty"`
	StartOffset        *string                `json:"startOffset,omitempty"`
	Status             *string                `json:"status,omitempty"`
	MatchDetails       *TestMatchDetailsInput `json:"matchDetails,omitempty"`
	IsMatchOfTheWeek   *bool                  `json:"isMatchOfTheWeek,omitempty"`
	Recalculate        bool                   `json:"recalculate,omitempty"`
}

type TestPatchMatchResponse struct {
	CompetitionID   string       `json:"competitionId"`
	CompetitionCode string       `json:"competitionCode"`
	Season          string       `json:"season"`
	Recalculated    bool         `json:"recalculated"`
	Match           models.Match `json:"match"`
}

type TestResetRequest struct {
	Recalculate      *bool    `json:"recalculate,omitempty"`
	ClearPredictions bool     `json:"clearPredictions,omitempty"`
	ClearPowerups    bool     `json:"clearPowerups,omitempty"`
	UserIDs          []string `json:"userIds,omitempty"`
	CompetitionCodes []string `json:"competitionCodes,omitempty"`
	MatchIDs         []int    `json:"matchIds,omitempty"`
}

type TestResetResponse struct {
	Message                     string `json:"message"`
	ClearedMatchOverrides       int    `json:"clearedMatchOverrides"`
	ClearedCompetitionOverrides int    `json:"clearedCompetitionOverrides"`
	ClearedMOTWOverrides        int    `json:"clearedMotwOverrides"`
	Recalculated                bool   `json:"recalculated"`
}

type TestSeedRequest struct {
	Competitions        []string `json:"competitions,omitempty"`
	Matchday            *int     `json:"matchday,omitempty"`
	UpcomingOffsetHours *int     `json:"upcomingOffsetHours,omitempty"`
	SpacingHours        *int     `json:"spacingHours,omitempty"`
	Status              string   `json:"status,omitempty"`
	ResetFirst          *bool    `json:"resetFirst,omitempty"`
	Recalculate         *bool    `json:"recalculate,omitempty"`
}

type TestSeededCompetitionSummary struct {
	CompetitionID   string `json:"competitionId"`
	CompetitionCode string `json:"competitionCode"`
	Season          string `json:"season"`
	CurrentMatchday int    `json:"currentMatchday"`
	MatchCount      int    `json:"matchCount"`
	MatchIDs        []int  `json:"matchIds"`
}

type TestSeedResponse struct {
	Message      string                         `json:"message"`
	SeededAt     time.Time                      `json:"seededAt"`
	Competitions []TestSeededCompetitionSummary `json:"competitions"`
	Recalculated bool                           `json:"recalculated"`
}

type TestDataState struct {
	Enabled             bool            `json:"enabled"`
	MatchOverrideCount  int             `json:"matchOverrideCount"`
	MatchIDs            []int           `json:"matchIds"`
	SyntheticMatchIDs   []int           `json:"syntheticMatchIds"`
	CompetitionMatchday map[string]int  `json:"competitionMatchdays"`
	MOTWOverrides       map[string]bool `json:"motwOverrides"`
}

type testMatchOverride struct {
	CompID   string
	CompCode string
	Season   string
	Match    models.Match
}

// TestDataStore is an in-memory overlay applied on top of baseline cache/data reads.
// Keeping test overrides in memory guarantees baseline disk caches stay uncorrupted,
// resets are atomic, and background football-data refreshes never overwrite test fixtures.
type TestDataStore struct {
	mu                sync.RWMutex
	matches           map[int]testMatchOverride
	compMatchdays     map[string]int             // compID -> currentMatchday
	motwOverrides     map[string]map[int]bool    // compID_season -> matchID -> isMotw
	syntheticMatchIDs map[int]bool               // match IDs injected (not in baseline)
}

func NewTestDataStore() *TestDataStore {
	return &TestDataStore{
		matches:           make(map[int]testMatchOverride),
		compMatchdays:     make(map[string]int),
		motwOverrides:     make(map[string]map[int]bool),
		syntheticMatchIDs: make(map[int]bool),
	}
}

func cloneMatch(m models.Match) models.Match {
	out := m
	if m.MatchDetails.Scorers != nil {
		out.MatchDetails.Scorers = append([]models.Player(nil), m.MatchDetails.Scorers...)
	} else {
		out.MatchDetails.Scorers = []models.Player{}
	}
	if m.MatchDetails.HomeLineup.Players != nil {
		out.MatchDetails.HomeLineup.Players = append([]models.Player(nil), m.MatchDetails.HomeLineup.Players...)
	}
	if m.MatchDetails.HomeBench.Players != nil {
		out.MatchDetails.HomeBench.Players = append([]models.Player(nil), m.MatchDetails.HomeBench.Players...)
	}
	if m.MatchDetails.AwayLineup.Players != nil {
		out.MatchDetails.AwayLineup.Players = append([]models.Player(nil), m.MatchDetails.AwayLineup.Players...)
	}
	if m.MatchDetails.AwayBench.Players != nil {
		out.MatchDetails.AwayBench.Players = append([]models.Player(nil), m.MatchDetails.AwayBench.Players...)
	}
	if m.MatchDetails.Substitutions != nil {
		out.MatchDetails.Substitutions = append([]models.Substitution(nil), m.MatchDetails.Substitutions...)
	}
	return out
}

func compSeasonKey(compID, season string) string {
	return compID + "_" + season
}

func (store *TestDataStore) getOverride(matchID int) (testMatchOverride, bool) {
	if store == nil {
		return testMatchOverride{}, false
	}
	store.mu.RLock()
	defer store.mu.RUnlock()
	ov, ok := store.matches[matchID]
	if !ok {
		return testMatchOverride{}, false
	}
	ov.Match = cloneMatch(ov.Match)
	return ov, true
}

func (store *TestDataStore) GetMatch(matchID int) (models.Match, bool) {
	ov, ok := store.getOverride(matchID)
	if !ok {
		return models.Match{}, false
	}
	return ov.Match, true
}

func (store *TestDataStore) HasOverridesForCompetition(compID, season string) bool {
	if store == nil {
		return false
	}
	store.mu.RLock()
	defer store.mu.RUnlock()

	if _, ok := store.compMatchdays[compID]; ok {
		return true
	}
	for _, ov := range store.matches {
		if ov.CompID == compID && (season == "" || ov.Season == "" || ov.Season == season) {
			return true
		}
	}
	if m, ok := store.motwOverrides[compSeasonKey(compID, season)]; ok && len(m) > 0 {
		return true
	}
	return false
}

func (store *TestDataStore) ApplyToCompetition(comp *footballdata.Competition) {
	if store == nil || comp == nil {
		return
	}
	compID := fmt.Sprint(comp.ID)

	store.mu.RLock()
	md, hasMD := store.compMatchdays[compID]
	hasAny := hasMD
	if !hasAny {
		for _, ov := range store.matches {
			if ov.CompID == compID {
				hasAny = true
				break
			}
		}
	}
	store.mu.RUnlock()

	if hasMD {
		comp.CurrentSeason.CurrentMatchday = md
	}
	if hasAny {
		comp.CurrentSeason.IsFinished = false
		comp.CurrentSeason.IsRetired = false
	}
}

func (store *TestDataStore) ApplyToSchedule(compID, season string, baseline []models.Match) []models.Match {
	if store == nil {
		return baseline
	}

	store.mu.RLock()
	compOverrides := make(map[int]models.Match)
	for id, ov := range store.matches {
		if ov.CompID == compID && (ov.Season == "" || season == "" || ov.Season == season) {
			compOverrides[id] = cloneMatch(ov.Match)
		}
	}
	store.mu.RUnlock()

	if len(compOverrides) == 0 {
		return baseline
	}

	result := make([]models.Match, 0, len(baseline)+len(compOverrides))
	seen := make(map[int]bool, len(baseline))

	for _, m := range baseline {
		if ov, exists := compOverrides[m.ID]; exists {
			result = append(result, ov)
			seen[m.ID] = true
		} else {
			result = append(result, m)
			seen[m.ID] = true
		}
	}

	var extras []models.Match
	for id, ov := range compOverrides {
		if !seen[id] {
			extras = append(extras, ov)
		}
	}
	sort.Slice(extras, func(i, j int) bool {
		if extras[i].StartTime.Equal(extras[j].StartTime) {
			return extras[i].ID < extras[j].ID
		}
		return extras[i].StartTime.Before(extras[j].StartTime)
	})
	result = append(result, extras...)

	return result
}

func (store *TestDataStore) ApplyToCasualMatches(compID, season string, casualIDs []int, byMatchday map[string][]int) ([]int, map[string][]int) {
	if store == nil {
		return casualIDs, byMatchday
	}

	key := compSeasonKey(compID, season)
	store.mu.RLock()
	overrides, hasOverrides := store.motwOverrides[key]
	if !hasOverrides || len(overrides) == 0 {
		store.mu.RUnlock()
		return casualIDs, byMatchday
	}
	ovCopy := make(map[int]bool, len(overrides))
	mdKeys := make(map[int]string, len(overrides))
	for mid, val := range overrides {
		ovCopy[mid] = val
		if mOv, ok := store.matches[mid]; ok {
			mdKeys[mid] = getMatchdayKey(mOv.Match)
		}
	}
	store.mu.RUnlock()

	outIDs := make([]int, 0, len(casualIDs)+len(ovCopy))
	seenID := make(map[int]bool, len(casualIDs))
	for _, id := range casualIDs {
		if forced, exists := ovCopy[id]; exists && !forced {
			continue
		}
		if !seenID[id] {
			outIDs = append(outIDs, id)
			seenID[id] = true
		}
	}

	outByMD := make(map[string][]int, len(byMatchday))
	for mdKey, ids := range byMatchday {
		filtered := make([]int, 0, len(ids))
		for _, id := range ids {
			if forced, exists := ovCopy[id]; exists && !forced {
				continue
			}
			filtered = append(filtered, id)
		}
		outByMD[mdKey] = filtered
	}

	var addedIDs []int
	for mid, forced := range ovCopy {
		if forced {
			addedIDs = append(addedIDs, mid)
		}
	}
	sort.Ints(addedIDs)

	for _, mid := range addedIDs {
		if !seenID[mid] {
			outIDs = append(outIDs, mid)
			seenID[mid] = true
		}
		mdKey := mdKeys[mid]
		if mdKey != "" && !slices.Contains(outByMD[mdKey], mid) {
			outByMD[mdKey] = append(outByMD[mdKey], mid)
		}
	}

	return outIDs, outByMD
}

func (store *TestDataStore) SnapshotState() *TestDataState {
	if store == nil {
		return &TestDataState{
			Enabled:             false,
			MatchIDs:            []int{},
			SyntheticMatchIDs:   []int{},
			CompetitionMatchday: map[string]int{},
			MOTWOverrides:       map[string]bool{},
		}
	}

	store.mu.RLock()
	defer store.mu.RUnlock()

	matchIDs := make([]int, 0, len(store.matches))
	for id := range store.matches {
		matchIDs = append(matchIDs, id)
	}
	sort.Ints(matchIDs)

	synthIDs := make([]int, 0, len(store.syntheticMatchIDs))
	for id := range store.syntheticMatchIDs {
		synthIDs = append(synthIDs, id)
	}
	sort.Ints(synthIDs)

	compMD := make(map[string]int, len(store.compMatchdays))
	for k, v := range store.compMatchdays {
		compMD[k] = v
	}

	motw := make(map[string]bool)
	for compKey, entries := range store.motwOverrides {
		for mid, val := range entries {
			motw[fmt.Sprintf("%s:%d", compKey, mid)] = val
		}
	}

	return &TestDataState{
		Enabled:             true,
		MatchOverrideCount:  len(matchIDs),
		MatchIDs:            matchIDs,
		SyntheticMatchIDs:   synthIDs,
		CompetitionMatchday: compMD,
		MOTWOverrides:       motw,
	}
}

func (s *PredictballAPIService) EnableTestDataStore() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.testDataStore == nil {
		s.testDataStore = NewTestDataStore()
	}
}

func (s *PredictballAPIService) GetTestDataState(ctx context.Context) (*TestDataState, error) {
	if s.testDataStore == nil {
		return nil, ErrTestDisabled
	}
	return s.testDataStore.SnapshotState(), nil
}

func validateTestStatus(raw string) (models.MatchStatus, error) {
	norm := strings.ToUpper(strings.TrimSpace(raw))
	if !validTestMatchStatuses[norm] {
		return "", fmt.Errorf("%w: unsupported match status %q", ErrTestInvalidInput, raw)
	}
	return models.MatchStatus(norm), nil
}

func resolveTestStartTime(
	now time.Time,
	startTime *string,
	offsetSec, offsetMin, offsetHours *int,
	offsetDur *string,
	fallback time.Time,
) (time.Time, bool, error) {
	if startTime != nil && strings.TrimSpace(*startTime) != "" {
		raw := strings.TrimSpace(*startTime)
		if t, err := time.Parse(time.RFC3339Nano, raw); err == nil {
			return t.UTC(), true, nil
		}
		if t, err := time.Parse(time.RFC3339, raw); err == nil {
			return t.UTC(), true, nil
		}
		return time.Time{}, false, fmt.Errorf("%w: invalid startTime %q (expected ISO-8601/RFC3339 UTC)", ErrTestInvalidInput, raw)
	}
	if offsetSec != nil {
		return now.Add(time.Duration(*offsetSec) * time.Second).UTC(), true, nil
	}
	if offsetMin != nil {
		return now.Add(time.Duration(*offsetMin) * time.Minute).UTC(), true, nil
	}
	if offsetHours != nil {
		return now.Add(time.Duration(*offsetHours) * time.Hour).UTC(), true, nil
	}
	if offsetDur != nil && strings.TrimSpace(*offsetDur) != "" {
		d, err := time.ParseDuration(strings.TrimSpace(*offsetDur))
		if err != nil {
			return time.Time{}, false, fmt.Errorf("%w: invalid startOffset %q: %v", ErrTestInvalidInput, *offsetDur, err)
		}
		return now.Add(d).UTC(), true, nil
	}
	return fallback, false, nil
}

func applyMatchDetailsInput(match *models.Match, in *TestMatchDetailsInput) {
	if match.MatchDetails.Scorers == nil {
		match.MatchDetails.Scorers = []models.Player{}
	}
	if match.MatchDetails.HomeLineup.TeamID == 0 {
		match.MatchDetails.HomeLineup.TeamID = match.HomeTeamID
	}
	if match.MatchDetails.AwayLineup.TeamID == 0 {
		match.MatchDetails.AwayLineup.TeamID = match.AwayTeamID
	}
	if match.MatchDetails.HomeBench.TeamID == 0 {
		match.MatchDetails.HomeBench.TeamID = match.HomeTeamID
	}
	if match.MatchDetails.AwayBench.TeamID == 0 {
		match.MatchDetails.AwayBench.TeamID = match.AwayTeamID
	}
	if in == nil {
		if match.MatchDetails.Duration == "" {
			match.MatchDetails.Duration = "REGULAR"
		}
		return
	}

	if in.Duration != nil {
		match.MatchDetails.Duration = strings.ToUpper(strings.TrimSpace(*in.Duration))
	}
	if match.MatchDetails.Duration == "" {
		match.MatchDetails.Duration = "REGULAR"
	}

	if in.HomeScore != nil {
		match.MatchDetails.HomeScore = *in.HomeScore
	}
	if in.AwayScore != nil {
		match.MatchDetails.AwayScore = *in.AwayScore
	}
	if in.LiveHomeScore != nil {
		match.MatchDetails.LiveHomeScore = *in.LiveHomeScore
	}
	if in.LiveAwayScore != nil {
		match.MatchDetails.LiveAwayScore = *in.LiveAwayScore
	}

	// Mirror regular-time / live score when only one pair is explicitly supplied
	isExtended := match.MatchDetails.Duration == "EXTRA_TIME" || match.MatchDetails.Duration == "PENALTY_SHOOTOUT"
	if in.HomeScore != nil && in.LiveHomeScore == nil {
		match.MatchDetails.LiveHomeScore = *in.HomeScore
	}
	if in.AwayScore != nil && in.LiveAwayScore == nil {
		match.MatchDetails.LiveAwayScore = *in.AwayScore
	}
	if !isExtended {
		if in.LiveHomeScore != nil && in.HomeScore == nil {
			match.MatchDetails.HomeScore = *in.LiveHomeScore
		}
		if in.LiveAwayScore != nil && in.AwayScore == nil {
			match.MatchDetails.AwayScore = *in.LiveAwayScore
		}
	}

	if in.Scorers != nil {
		match.MatchDetails.Scorers = append([]models.Player{}, (*in.Scorers)...)
	}
	if in.HomeLineup != nil {
		lineup := *in.HomeLineup
		if lineup.TeamID == 0 {
			lineup.TeamID = match.HomeTeamID
		}
		lineup.Players = append([]models.Player{}, lineup.Players...)
		match.MatchDetails.HomeLineup = lineup
	}
	if in.HomeBench != nil {
		bench := *in.HomeBench
		if bench.TeamID == 0 {
			bench.TeamID = match.HomeTeamID
		}
		bench.Players = append([]models.Player{}, bench.Players...)
		match.MatchDetails.HomeBench = bench
	}
	if in.AwayLineup != nil {
		lineup := *in.AwayLineup
		if lineup.TeamID == 0 {
			lineup.TeamID = match.AwayTeamID
		}
		lineup.Players = append([]models.Player{}, lineup.Players...)
		match.MatchDetails.AwayLineup = lineup
	}
	if in.AwayBench != nil {
		bench := *in.AwayBench
		if bench.TeamID == 0 {
			bench.TeamID = match.AwayTeamID
		}
		bench.Players = append([]models.Player{}, bench.Players...)
		match.MatchDetails.AwayBench = bench
	}
	if in.Substitutions != nil {
		match.MatchDetails.Substitutions = append([]models.Substitution{}, (*in.Substitutions)...)
	}
}

func (s *PredictballAPIService) resolveCompetitionTarget(ctx context.Context, codeOrID string, seasonInput string) (string, string, string, *footballdata.Competition, error) {
	codeOrID = strings.TrimSpace(codeOrID)
	if codeOrID == "" {
		return "", "", "", nil, fmt.Errorf("%w: competitionCode is required", ErrTestInvalidInput)
	}

	comp, err := s.GetCompetition(ctx, codeOrID)
	if err != nil || comp == nil {
		// Fallback: check the catalog
		entry := catalogEntryFor(codeOrID)
		if entry == nil {
			return "", "", "", nil, fmt.Errorf("%w: competition %q not found", ErrTestNotFound, codeOrID)
		}
		// Create a minimal competition object from catalog entry
		comp = &footballdata.Competition{
			ID:   parseCompetitionID(entry.ID),
			Name: entry.Name,
			Code: entry.Code,
			CurrentSeason: footballdata.Season{
				ID:              1,
				StartDate:       "2026-08-01",
				EndDate:         "2027-05-31",
				CurrentMatchday: 10,
			},
		}
		if comp.Code == "" {
			comp.Code = entry.ID
		}
	}

	compID := fmt.Sprint(comp.ID)
	if compID == "0" {
		compID = codeOrID
	}
	compCode := comp.Code
	if compCode == "" {
		compCode = codeOrID
	}
	season := resolveSeasonString(comp, seasonInput)
	if season == "" {
		season = "2026"
	}
	return compID, compCode, season, comp, nil
}

func parseCompetitionID(id string) int {
	if n, err := strconv.Atoi(id); err == nil {
		return n
	}
	return 0
}

func (s *PredictballAPIService) UpsertTestMatches(ctx context.Context, req TestUpsertMatchesRequest) (*TestUpsertMatchesResponse, error) {
	if s.testDataStore == nil {
		return nil, ErrTestDisabled
	}

	inputs := req.Matches
	if len(inputs) == 0 && req.Match != nil {
		inputs = []TestMatchInput{*req.Match}
	}

	compCodeInput := strings.TrimSpace(req.CompetitionCode)
	if compCodeInput == "" && len(inputs) > 0 {
		compCodeInput = strings.TrimSpace(inputs[0].CompetitionCode)
	}
	seasonInput := strings.TrimSpace(req.Season)
	if seasonInput == "" && len(inputs) > 0 {
		seasonInput = strings.TrimSpace(inputs[0].Season)
	}

	if len(inputs) == 0 && req.CurrentMatchday == nil {
		return nil, fmt.Errorf("%w: at least one match or currentMatchday is required", ErrTestInvalidInput)
	}

	compID, compCode, season, _, err := s.resolveCompetitionTarget(ctx, compCodeInput, seasonInput)
	if err != nil {
		return nil, err
	}

	baselineSchedule, _ := s.getBaselineMatchSchedule(ctx, compCode, season)
	baselineMap := make(map[int]models.Match, len(baselineSchedule))
	for _, m := range baselineSchedule {
		baselineMap[m.ID] = m
	}

	now := time.Now().UTC()
	resolvedMatches := make([]models.Match, 0, len(inputs))
	newOverrides := make([]testMatchOverride, 0, len(inputs))
	motwUpdates := make(map[int]bool)
	syntheticFlags := make(map[int]bool)

	for idx, in := range inputs {
		if in.ID <= 0 {
			return nil, fmt.Errorf("%w: matches[%d].id must be > 0", ErrTestInvalidInput, idx)
		}

		var base models.Match
		isExisting := false
		if ov, ok := s.testDataStore.getOverride(in.ID); ok {
			base = ov.Match
			isExisting = true
		} else if bm, ok := baselineMap[in.ID]; ok {
			base = cloneMatch(bm)
			isExisting = true
		} else {
			base = models.Match{
				ID:        in.ID,
				Matchday:  1,
				Stage:     "REGULAR_SEASON",
				StartTime: now.Add(24 * time.Hour),
				Status:    models.MatchStatus("TIMED"),
				MatchDetails: models.MatchDetails{
					Duration: "REGULAR",
					Scorers:  []models.Player{},
				},
			}
			syntheticFlags[in.ID] = true
		}

		if in.Matchday != nil {
			base.Matchday = *in.Matchday
		}
		if in.Stage != nil {
			base.Stage = strings.TrimSpace(*in.Stage)
		}
		if in.HomeTeamID != nil {
			base.HomeTeamID = *in.HomeTeamID
		}
		if in.AwayTeamID != nil {
			base.AwayTeamID = *in.AwayTeamID
		}

		if !isExisting && (base.HomeTeamID == 0 || base.AwayTeamID == 0) {
			return nil, fmt.Errorf("%w: matches[%d] (id=%d) requires homeTeamId and awayTeamId for newly injected matches", ErrTestInvalidInput, idx, in.ID)
		}

		st, _, err := resolveTestStartTime(now, in.StartTime, in.StartOffsetSeconds, in.StartOffsetMinutes, in.StartOffsetHours, in.StartOffset, base.StartTime)
		if err != nil {
			return nil, err
		}
		base.StartTime = st

		if in.Status != nil {
			status, err := validateTestStatus(*in.Status)
			if err != nil {
				return nil, err
			}
			base.Status = status
		}

		applyMatchDetailsInput(&base, in.MatchDetails)

		if in.IsMatchOfTheWeek != nil {
			motwUpdates[in.ID] = *in.IsMatchOfTheWeek
		}

		newOverrides = append(newOverrides, testMatchOverride{
			CompID:   compID,
			CompCode: compCode,
			Season:   season,
			Match:    cloneMatch(base),
		})
		resolvedMatches = append(resolvedMatches, cloneMatch(base))
	}

	s.testDataStore.mu.Lock()
	for _, ov := range newOverrides {
		s.testDataStore.matches[ov.Match.ID] = ov
		if syntheticFlags[ov.Match.ID] {
			s.testDataStore.syntheticMatchIDs[ov.Match.ID] = true
		}
	}
	if req.CurrentMatchday != nil {
		s.testDataStore.compMatchdays[compID] = *req.CurrentMatchday
	}
	if len(motwUpdates) > 0 {
		key := compSeasonKey(compID, season)
		if s.testDataStore.motwOverrides[key] == nil {
			s.testDataStore.motwOverrides[key] = make(map[int]bool)
		}
		for mid, isMotw := range motwUpdates {
			s.testDataStore.motwOverrides[key][mid] = isMotw
		}
	}
	s.testDataStore.mu.Unlock()

	recalculated := false
	if req.Recalculate {
		if _, err := s.RecalculateScoring(ctx, compID); err != nil {
			return nil, err
		}
		recalculated = true
	}

	return &TestUpsertMatchesResponse{
		CompetitionID:   compID,
		CompetitionCode: compCode,
		Season:          season,
		CurrentMatchday: req.CurrentMatchday,
		Recalculated:    recalculated,
		Matches:         resolvedMatches,
	}, nil
}

func (s *PredictballAPIService) findBaselineMatch(ctx context.Context, matchID int, compCodeHint string, seasonHint string) (string, string, string, models.Match, bool) {
	if compCodeHint != "" {
		compID, compCode, season, _, err := s.resolveCompetitionTarget(ctx, compCodeHint, seasonHint)
		if err == nil {
			sched, _ := s.getBaselineMatchSchedule(ctx, compCode, season)
			for _, m := range sched {
				if m.ID == matchID {
					return compID, compCode, season, cloneMatch(m), true
				}
			}
		}
		return "", "", "", models.Match{}, false
	}

	comps, err := s.GetCompetitions(ctx)
	if err != nil {
		return "", "", "", models.Match{}, false
	}
	for _, c := range comps {
		season := resolveSeasonString(&c, seasonHint)
		if season == "" {
			season = "2026"
		}
		sched, _ := s.getBaselineMatchSchedule(ctx, c.Code, season)
		for _, m := range sched {
			if m.ID == matchID {
				return fmt.Sprint(c.ID), c.Code, season, cloneMatch(m), true
			}
		}
	}
	return "", "", "", models.Match{}, false
}

func (s *PredictballAPIService) PatchTestMatch(ctx context.Context, matchID int, req TestPatchMatchRequest) (*TestPatchMatchResponse, error) {
	if s.testDataStore == nil {
		return nil, ErrTestDisabled
	}
	if matchID <= 0 {
		return nil, fmt.Errorf("%w: invalid match id %d", ErrTestInvalidInput, matchID)
	}

	var ov testMatchOverride
	found := false
	if existing, ok := s.testDataStore.getOverride(matchID); ok {
		ov = existing
		found = true
	} else {
		compID, compCode, season, baseMatch, ok := s.findBaselineMatch(ctx, matchID, req.CompetitionCode, req.Season)
		if ok {
			ov = testMatchOverride{
				CompID:   compID,
				CompCode: compCode,
				Season:   season,
				Match:    baseMatch,
			}
			found = true
		}
	}

	if !found {
		return nil, fmt.Errorf("%w: match %d not found (inject it first via POST /api/test/competitions/{code}/matches)", ErrTestNotFound, matchID)
	}

	now := time.Now().UTC()
	m := ov.Match

	if req.Matchday != nil {
		m.Matchday = *req.Matchday
	}
	if req.Stage != nil {
		m.Stage = strings.TrimSpace(*req.Stage)
	}
	if req.HomeTeamID != nil {
		m.HomeTeamID = *req.HomeTeamID
	}
	if req.AwayTeamID != nil {
		m.AwayTeamID = *req.AwayTeamID
	}

	st, _, err := resolveTestStartTime(now, req.StartTime, req.StartOffsetSeconds, req.StartOffsetMinutes, req.StartOffsetHours, req.StartOffset, m.StartTime)
	if err != nil {
		return nil, err
	}
	m.StartTime = st

	if req.Status != nil {
		status, err := validateTestStatus(*req.Status)
		if err != nil {
			return nil, err
		}
		m.Status = status
	}

	applyMatchDetailsInput(&m, req.MatchDetails)

	ov.Match = cloneMatch(m)

	s.testDataStore.mu.Lock()
	s.testDataStore.matches[matchID] = ov
	if req.IsMatchOfTheWeek != nil {
		key := compSeasonKey(ov.CompID, ov.Season)
		if s.testDataStore.motwOverrides[key] == nil {
			s.testDataStore.motwOverrides[key] = make(map[int]bool)
		}
		s.testDataStore.motwOverrides[key][matchID] = *req.IsMatchOfTheWeek
	}
	s.testDataStore.mu.Unlock()

	recalculated := false
	if req.Recalculate {
		if _, err := s.RecalculateScoring(ctx, ov.CompID); err != nil {
			return nil, err
		}
		recalculated = true
	}

	return &TestPatchMatchResponse{
		CompetitionID:   ov.CompID,
		CompetitionCode: ov.CompCode,
		Season:          ov.Season,
		Recalculated:    recalculated,
		Match:           cloneMatch(m),
	}, nil
}

func (s *PredictballAPIService) ResetTestData(ctx context.Context, req TestResetRequest) (*TestResetResponse, error) {
	if s.testDataStore == nil {
		return nil, ErrTestDisabled
	}

	var targetUserIDs map[string]bool
	if len(req.UserIDs) > 0 {
		targetUserIDs = make(map[string]bool, len(req.UserIDs))
		for _, rawUID := range req.UserIDs {
			uid := strings.TrimSpace(rawUID)
			if uid == "" || uid == "." || strings.Contains(uid, "..") || strings.Contains(uid, "/") || strings.Contains(uid, "\\") {
				return nil, fmt.Errorf("%w: invalid userId %q", ErrTestInvalidInput, rawUID)
			}
			targetUserIDs[uid] = true
		}
	}

	s.testDataStore.mu.Lock()
	clearedMatches := len(s.testDataStore.matches)
	clearedComps := len(s.testDataStore.compMatchdays)
	clearedMOTW := 0
	for _, m := range s.testDataStore.motwOverrides {
		clearedMOTW += len(m)
	}

	overriddenMatchIDs := make(map[int]bool, len(s.testDataStore.matches))
	for mid := range s.testDataStore.matches {
		overriddenMatchIDs[mid] = true
	}

	s.testDataStore.matches = make(map[int]testMatchOverride)
	s.testDataStore.compMatchdays = make(map[string]int)
	s.testDataStore.motwOverrides = make(map[string]map[int]bool)
	s.testDataStore.syntheticMatchIDs = make(map[int]bool)
	s.testDataStore.mu.Unlock()

	if req.ClearPredictions || req.ClearPowerups {
		targetCompIDs := make(map[string]bool)
		for _, code := range req.CompetitionCodes {
			if id, err := s.ResolveCompetitionID(ctx, code); err == nil && id != "" {
				targetCompIDs[id] = true
			} else if trimmed := strings.TrimSpace(code); trimmed != "" {
				targetCompIDs[trimmed] = true
			}
		}

		targetMatchIDs := make(map[int]bool)
		if len(req.MatchIDs) > 0 {
			for _, id := range req.MatchIDs {
				targetMatchIDs[id] = true
			}
		} else if len(targetUserIDs) == 0 {
			// When no specific users or match IDs are given, scope cleanup to overridden match IDs
			targetMatchIDs = overriddenMatchIDs
		}

		s.clearTestUserData(targetUserIDs, targetCompIDs, targetMatchIDs, req.ClearPredictions, req.ClearPowerups)
	}

	shouldRecalculate := true
	if req.Recalculate != nil {
		shouldRecalculate = *req.Recalculate
	}
	recalculated := false
	if shouldRecalculate {
		if _, err := s.RecalculateScoring(ctx); err != nil {
			return nil, err
		}
		recalculated = true
	}

	return &TestResetResponse{
		Message:                     "test data reset to baseline",
		ClearedMatchOverrides:       clearedMatches,
		ClearedCompetitionOverrides: clearedComps,
		ClearedMOTWOverrides:        clearedMOTW,
		Recalculated:                recalculated,
	}, nil
}

func (s *PredictballAPIService) clearTestUserData(targetUserIDs map[string]bool, targetCompIDs map[string]bool, targetMatchIDs map[int]bool, clearPredictions bool, clearPowerups bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	usersRoot := filepath.Join("data", "users")
	entries, err := os.ReadDir(usersRoot)
	if err != nil {
		return
	}

	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		uid := e.Name()
		if len(targetUserIDs) > 0 && !targetUserIDs[uid] {
			continue
		}

		compRoot := filepath.Join(usersRoot, uid, "competition")
		compEntries, err := os.ReadDir(compRoot)
		if err != nil {
			continue
		}
		for _, ce := range compEntries {
			if !ce.IsDir() {
				continue
			}
			cid := ce.Name()
			if len(targetCompIDs) > 0 && !targetCompIDs[cid] {
				continue
			}

			if clearPredictions {
				predPath := filepath.Join(compRoot, cid, "predictions.json")
				if len(targetMatchIDs) == 0 {
					_ = os.Remove(predPath)
				} else if data, err := os.ReadFile(predPath); err == nil {
					var preds []models.Prediction
					if json.Unmarshal(data, &preds) == nil {
						kept := make([]models.Prediction, 0, len(preds))
						for _, p := range preds {
							if !targetMatchIDs[p.MatchID] {
								kept = append(kept, p)
							}
						}
						if len(kept) != len(preds) {
							if b, err := json.MarshalIndent(kept, "", "  "); err == nil {
								_ = os.WriteFile(predPath, b, 0644)
							}
						}
					}
				}
			}

			if clearPowerups {
				powerupsPath := filepath.Join(compRoot, cid, "powerups.json")
				if len(targetMatchIDs) == 0 {
					_ = os.Remove(powerupsPath)
				} else if data, err := os.ReadFile(powerupsPath); err == nil {
					var pData models.PowerupsData
					if json.Unmarshal(data, &pData) == nil {
						changed := false
						for i, md := range pData.Matchdays {
							if targetMatchIDs[md.DoubleScorerMatchId] {
								md.DoubleScorerMatchId = 0
								md.DoubleScorerId = 0
								changed = true
							}
							if targetMatchIDs[md.TripleScoreMatchId] {
								md.TripleScoreMatchId = 0
								changed = true
							}
							if targetMatchIDs[md.ReversalMatchId] {
								md.ReversalMatchId = 0
								changed = true
							}
							pData.Matchdays[i] = md
						}
						if changed {
							if b, err := json.MarshalIndent(pData, "", "  "); err == nil {
								_ = os.WriteFile(powerupsPath, b, 0644)
							}
						}
					}
				}
			}
		}
	}
}

func (s *PredictballAPIService) SeedTestData(ctx context.Context, req TestSeedRequest) (*TestSeedResponse, error) {
	if s.testDataStore == nil {
		return nil, ErrTestDisabled
	}

	resetFirst := true
	if req.ResetFirst != nil {
		resetFirst = *req.ResetFirst
	}
	if resetFirst {
		noRecalc := false
		if _, err := s.ResetTestData(ctx, TestResetRequest{Recalculate: &noRecalc}); err != nil {
			return nil, err
		}
	}

	offsetHours := 12
	if req.UpcomingOffsetHours != nil {
		offsetHours = *req.UpcomingOffsetHours
	}
	spacingHours := 2
	if req.SpacingHours != nil && *req.SpacingHours >= 0 {
		spacingHours = *req.SpacingHours
	}

	targetStatus := models.MatchStatus("TIMED")
	if strings.TrimSpace(req.Status) != "" {
		st, err := validateTestStatus(req.Status)
		if err != nil {
			return nil, err
		}
		targetStatus = st
	}

	requestedCodes := req.Competitions
	if len(requestedCodes) == 0 {
		// Default to PL and PD. Register them in the catalog if missing.
		requestedCodes = []string{"PL", "PD"}
		for _, code := range requestedCodes {
			if catalogEntryFor(code) == nil {
				entry := models.CompetitionEntry{
					ID:   map[string]string{"PL": "2021", "PD": "2014"}[code],
					Code: code,
					Name: map[string]string{"PL": "Premier League", "PD": "Primera Division"}[code],
					Sport: models.SportFootball,
					Source: models.CompetitionSource{Type: "football-data"},
				}
				if entry.ID == "" {
					entry.ID = code
				}
				_ = upsertCompetitionCatalog(entry)
			}
		}
	}

	now := time.Now().UTC().Truncate(time.Minute)
	summaries := make([]TestSeededCompetitionSummary, 0, len(requestedCodes))

	for compIdx, code := range requestedCodes {
		// Ensure the competition is registered in the catalog
		if catalogEntryFor(code) == nil {
			entry := models.CompetitionEntry{
				ID:   code,
				Code: code,
				Name: code,
				Sport: models.SportFootball,
				Source: models.CompetitionSource{Type: "football-data"},
			}
			_ = upsertCompetitionCatalog(entry)
		}

		compID, compCode, season, comp, err := s.resolveCompetitionTarget(ctx, code, "")
		if err != nil {
			// Fallback: use the code as compID if resolution fails
			compID = code
			compCode = code
			season = "2026"
			comp = &footballdata.Competition{
				ID: 0,
				Code: code,
				CurrentSeason: footballdata.Season{CurrentMatchday: 10},
			}
		}

		compIDNum := 0
		if comp != nil {
			compIDNum = comp.ID
		}
		if compIDNum == 0 {
			compIDNum = map[string]int{"PL": 2021, "PD": 2014}[code]
		}

		baseline, err := s.getBaselineMatchSchedule(ctx, compCode, season)
		if err != nil || len(baseline) == 0 {
			// Create synthetic baseline matches for this competition
			baseline = createSyntheticBaselineMatches(compIDNum, compCode, 10)
		}

		targetMatchday := 10
		if comp != nil && comp.CurrentSeason.CurrentMatchday > 0 {
			targetMatchday = comp.CurrentSeason.CurrentMatchday
		}
		if req.Matchday != nil && *req.Matchday > 0 {
			targetMatchday = *req.Matchday
		}

		var mdMatches []models.Match
		for _, m := range baseline {
			if m.Matchday == targetMatchday && m.HomeTeamID > 0 && m.AwayTeamID > 0 {
				mdMatches = append(mdMatches, cloneMatch(m))
			}
		}

		// Fallback to first valid matchday present in schedule if currentMatchday has no matches
		if len(mdMatches) == 0 {
			minMD := 0
			for _, m := range baseline {
				if m.Matchday > 0 && m.HomeTeamID > 0 && m.AwayTeamID > 0 {
					if minMD == 0 || m.Matchday < minMD {
						minMD = m.Matchday
					}
				}
			}
			if minMD > 0 {
				targetMatchday = minMD
				for _, m := range baseline {
					if m.Matchday == targetMatchday && m.HomeTeamID > 0 && m.AwayTeamID > 0 {
						mdMatches = append(mdMatches, cloneMatch(m))
					}
				}
			}
		}

		sort.Slice(mdMatches, func(i, j int) bool {
			return mdMatches[i].ID < mdMatches[j].ID
		})

		seededIDs := make([]int, 0, len(mdMatches))
		s.testDataStore.mu.Lock()
		if targetMatchday > 0 {
			s.testDataStore.compMatchdays[compID] = targetMatchday
		}
		for i, m := range mdMatches {
			// Keep all matches within ~1-2 days from now (inside Predictions Calendar [-1d, +3d] window)
			hoursDelta := offsetHours + (i * spacingHours) + compIdx
			if hoursDelta > 48 && offsetHours <= 24 {
				hoursDelta = offsetHours + (i % 24)
			}
			m.StartTime = now.Add(time.Duration(hoursDelta) * time.Hour)
			m.Status = targetStatus
			m.MatchDetails.HomeScore = 0
			m.MatchDetails.AwayScore = 0
			m.MatchDetails.LiveHomeScore = 0
			m.MatchDetails.LiveAwayScore = 0
			m.MatchDetails.Scorers = []models.Player{}
			if m.MatchDetails.Duration == "" {
				m.MatchDetails.Duration = "REGULAR"
			}

			s.testDataStore.matches[m.ID] = testMatchOverride{
				CompID:   compID,
				CompCode: compCode,
				Season:   season,
				Match:    m,
			}
			seededIDs = append(seededIDs, m.ID)
		}
		s.testDataStore.mu.Unlock()

		summaries = append(summaries, TestSeededCompetitionSummary{
			CompetitionID:   compID,
			CompetitionCode: compCode,
			Season:          season,
			CurrentMatchday: targetMatchday,
			MatchCount:      len(seededIDs),
			MatchIDs:        seededIDs,
		})
	}

	shouldRecalculate := true
	if req.Recalculate != nil {
		shouldRecalculate = *req.Recalculate
	}
	recalculated := false
	if shouldRecalculate {
		if _, err := s.RecalculateScoring(ctx); err != nil {
			return nil, err
		}
		recalculated = true
	}

	return &TestSeedResponse{
		Message:      "baseline fixtures seeded",
		SeededAt:     now,
		Competitions: summaries,
		Recalculated: recalculated,
	}, nil
}

// createSyntheticBaselineMatches generates synthetic match data for a competition
// when no baseline data exists (e.g. offline mode with empty cache).
func createSyntheticBaselineMatches(compID int, compCode string, matchday int) []models.Match {
	now := time.Now().UTC()
	matches := make([]models.Match, 0, 10)
	baseID := compID * 100000 + matchday * 1000
	for i := 0; i < 10; i++ {
		matches = append(matches, models.Match{
			ID:         baseID + i,
			Sport:      models.SportFootball,
			Matchday:   matchday,
			Stage:      "REGULAR_SEASON",
			HomeTeamID: 1000 + i*2,
			AwayTeamID: 1001 + i*2,
			StartTime:  now.Add(time.Duration(i*2+1) * time.Hour),
			Status:     models.MatchStatus("TIMED"),
			MatchDetails: models.MatchDetails{
				Duration: "REGULAR",
				Scorers:  []models.Player{},
			},
		})
	}
	return matches
}
