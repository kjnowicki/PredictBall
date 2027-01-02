package services

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"predictball_api/models"
	"regexp"
	"strings"
	"sync"
	"time"
)

const competitionCatalogFile = "data/competitions.json"

// ErrInvalidCompetitionID marks a registration failure caused by an unsafe
// competition id; handlers map it to HTTP 400 instead of 500.
var ErrInvalidCompetitionID = errors.New("invalid competition id")

// maxCompetitionIDLength caps ids that become directory names under
// data/competitions/ and cache file names.
const maxCompetitionIDLength = 64

// competitionIDPattern allows only characters that are safe in filesystem
// paths and upstream URLs: no path separators, no dot segments, no
// whitespace or control characters.
var competitionIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// ValidateCompetitionID reports whether id is safe to embed in filesystem
// paths. Competition ids become directory names under data/competitions/
// (league, schedule and cache files), so ids containing path separators,
// dot segments or other non-id characters are rejected.
func ValidateCompetitionID(id string) error {
	switch {
	case strings.TrimSpace(id) == "":
		return fmt.Errorf("%w: id is required", ErrInvalidCompetitionID)
	case len(id) > maxCompetitionIDLength:
		return fmt.Errorf("%w: must be at most %d characters", ErrInvalidCompetitionID, maxCompetitionIDLength)
	case !competitionIDPattern.MatchString(id):
		return fmt.Errorf("%w: only letters, digits, underscores and hyphens are allowed", ErrInvalidCompetitionID)
	}
	return nil
}

var (
	catalogCache     []models.CompetitionEntry
	catalogCacheTime time.Time
	catalogMu        sync.RWMutex
)

// readCompetitionCatalog returns the unified competition catalog. A missing
// or unreadable file means no competitions are registered.
// Uses an in-memory cache invalidated by file mtime to avoid repeated disk I/O.
func readCompetitionCatalog() []models.CompetitionEntry {
	info, err := os.Stat(competitionCatalogFile)
	if err != nil {
		return nil
	}

	catalogMu.RLock()
	if catalogCache != nil && info.ModTime().Equal(catalogCacheTime) {
		defer catalogMu.RUnlock()
		return catalogCache
	}
	catalogMu.RUnlock()

	data, err := os.ReadFile(competitionCatalogFile)
	if err != nil {
		return nil
	}
	var entries []models.CompetitionEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil
	}

	catalogMu.Lock()
	catalogCache = entries
	catalogCacheTime = info.ModTime()
	catalogMu.Unlock()
	return entries
}

func writeCompetitionCatalog(entries []models.CompetitionEntry) error {
	if err := os.MkdirAll("data", 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(competitionCatalogFile, data, 0644); err != nil {
		return err
	}
	// Invalidate cache so next read picks up the new data
	catalogMu.Lock()
	catalogCache = nil
	catalogCacheTime = time.Time{}
	catalogMu.Unlock()
	return nil
}

// catalogEntryFor finds a catalog entry by ID or Code, case-insensitively.
func catalogEntryFor(code string) *models.CompetitionEntry {
	entries := readCompetitionCatalog()
	for i := range entries {
		if strings.EqualFold(entries[i].ID, code) || (entries[i].Code != "" && strings.EqualFold(entries[i].Code, code)) {
			return &entries[i]
		}
	}
	return nil
}

// upsertCompetitionCatalog adds the entry or replaces the existing entry with
// a matching (case-insensitive) ID, so re-registering a competition is safe.
func upsertCompetitionCatalog(entry models.CompetitionEntry) error {
	entries := readCompetitionCatalog()
	for i := range entries {
		if strings.EqualFold(entries[i].ID, entry.ID) {
			entries[i] = entry
			return writeCompetitionCatalog(entries)
		}
	}
	entries = append(entries, entry)
	return writeCompetitionCatalog(entries)
}

// removeCompetitionCatalogEntry drops the entry matching the given ID or Code.
func removeCompetitionCatalogEntry(code string) error {
	entries := readCompetitionCatalog()
	kept := make([]models.CompetitionEntry, 0, len(entries))
	removed := false
	for _, e := range entries {
		if strings.EqualFold(e.ID, code) || (e.Code != "" && strings.EqualFold(e.Code, code)) {
			removed = true
			continue
		}
		kept = append(kept, e)
	}
	if !removed {
		return nil
	}
	return writeCompetitionCatalog(kept)
}
