package services

import "predictball_api/models"

// SportProvider encapsulates what PredictBall knows about a single sport:
// which competitions belong to it and which prediction features it supports.
// Sports are code-defined; adding a sport means implementing this interface
// and registering the provider in sportRegistry (see docs/adr/0001-sport-provider-registry.md).
type SportProvider interface {
	// Code is the sport's stable identifier, used in URLs and match records.
	Code() string
	// Name is the sport's human-readable name.
	Name() string
	// IsCompetition reports whether the given competition code/ID belongs to this sport.
	IsCompetition(code string) bool
	// SupportsPowerups reports whether the sport supports matchday power-ups.
	SupportsPowerups() bool
}

type footballSport struct{}

func (footballSport) Code() string { return models.SportFootball }
func (footballSport) Name() string { return "Football" }

// IsCompetition is always true: football is the default sport and claims
// every competition not claimed by an earlier provider in the registry.
func (footballSport) IsCompetition(string) bool { return true }

func (footballSport) SupportsPowerups() bool { return true }

type basketballSport struct{}

func (basketballSport) Code() string { return models.SportBasketball }
func (basketballSport) Name() string { return "Basketball" }

func (basketballSport) IsCompetition(code string) bool { return basketballLeagueFor(code) != nil }

func (basketballSport) SupportsPowerups() bool { return false }

// sportRegistry is ordered: each sport claims its competitions first, and the
// last entry (football) is the fallback for everything else.
var sportRegistry = []SportProvider{
	basketballSport{},
	footballSport{},
}

// SportProviderFor returns the sport that owns the given competition code/ID.
func SportProviderFor(code string) SportProvider {
	for _, sport := range sportRegistry {
		if sport.IsCompetition(code) {
			return sport
		}
	}
	return sportRegistry[len(sportRegistry)-1]
}

// SportForCode returns the sport code owning the given competition code/ID.
func SportForCode(code string) string {
	return SportProviderFor(code).Code()
}

// RegisteredSportCodes lists the codes of all registered sports.
func RegisteredSportCodes() []string {
	codes := make([]string, 0, len(sportRegistry))
	for _, sport := range sportRegistry {
		codes = append(codes, sport.Code())
	}
	return codes
}

// SportInfo describes a registered sport for frontend consumers (the admin
// panel's sport dropdown and the top-bar sport selector).
type SportInfo struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// RegisteredSports lists all registered sports in registry order.
func RegisteredSports() []SportInfo {
	sports := make([]SportInfo, 0, len(sportRegistry))
	for _, sport := range sportRegistry {
		sports = append(sports, SportInfo{Code: sport.Code(), Name: sport.Name()})
	}
	return sports
}
