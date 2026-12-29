package models

// CompetitionEntry is one row of the unified competition catalog stored at
// data/competitions.json. Every competition of every sport is registered
// through the admin panel; the catalog replaces sport-specific in-code
// registries (see docs/adr/0001-sport-provider-registry.md).
type CompetitionEntry struct {
	// ID is the canonical competition identifier used in URLs and data paths
	// (a numeric football-data.org ID such as "2001", or a virtual code such
	// as "NBA").
	ID string `json:"id"`
	// Code is an optional alternate lookup code (football-data.org codes
	// such as "DSA").
	Code string `json:"code,omitempty"`
	Name string `json:"name"`
	// Sport is the owning sport code (models.SportFootball, models.SportBasketball, ...).
	Sport string `json:"sport"`
	// Source points at the upstream adapter serving this competition's data.
	Source CompetitionSource `json:"source"`
}

// CompetitionSource identifies the upstream data adapter for a competition.
type CompetitionSource struct {
	// Type is the adapter kind: "football-data" or "espn".
	Type string `json:"type"`
	// Slug is the adapter-specific path segment (e.g. the ESPN sport slug "nba").
	Slug string `json:"slug,omitempty"`
}
