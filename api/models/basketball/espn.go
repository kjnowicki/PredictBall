package basketball

// ESPN public scoreboard API response types (site.api.espn.com).
// All ESPN JSON shape knowledge is isolated in this package so the rest
// of the codebase only deals with predictball models.

type Scoreboard struct {
	Events []Event `json:"events"`
}

type Event struct {
	ID           string             `json:"id"`
	Date         string             `json:"date"`
	Status       EventStatus        `json:"status"`
	Competitions []EventCompetition `json:"competitions"`
}

type EventStatus struct {
	Completed bool       `json:"completed"`
	Detail    string     `json:"detail"`
	Type      StatusType `json:"type"`
}

type StatusType struct {
	ID          string `json:"id"`
	State       string `json:"state"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type EventCompetition struct {
	Competitors []Competitor `json:"competitors"`
}

type Competitor struct {
	HomeAway string         `json:"homeAway"`
	Score    string         `json:"score"`
	Team     CompetitorTeam `json:"team"`
}

type CompetitorTeam struct {
	ID               string `json:"id"`
	DisplayName      string `json:"displayName"`
	ShortDisplayName string `json:"shortDisplayName"`
	Abbreviation     string `json:"abbreviation"`
	Logo             string `json:"logo"`
}
