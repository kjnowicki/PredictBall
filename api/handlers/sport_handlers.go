package handlers

import (
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"strings"

	"predictball_api/services"
)

// sportFromPath normalizes the {code} path segment to a registered sport
// code; an unregistered sport is a 404.
func sportFromPath(w http.ResponseWriter, r *http.Request) (string, bool) {
	code := r.PathValue("code")
	for _, registered := range services.RegisteredSportCodes() {
		if strings.EqualFold(code, registered) {
			return registered, true
		}
	}
	http.Error(w, fmt.Sprintf("Unknown sport: %s", code), http.StatusNotFound)
	return "", false
}

// validateSportCompetition ensures the {compId} path segment belongs to the
// requested sport; a competition owned by a different sport (or an
// unregistered one, which football claims by fallback) is a 400.
func validateSportCompetition(w http.ResponseWriter, r *http.Request, sport string) bool {
	compID := r.PathValue("compId")
	if owner := services.SportForCode(compID); owner != sport {
		http.Error(w, fmt.Sprintf("Competition %s does not belong to sport %s", compID, sport), http.StatusBadRequest)
		return false
	}
	return true
}

func (h *APIHandler) HandleGetSportCompetitions(w http.ResponseWriter, r *http.Request) {
	sport, ok := sportFromPath(w, r)
	if !ok {
		return
	}
	entries, err := h.Service.GetCompetitionsForSport(r.Context(), sport)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	WriteJSON(w, http.StatusOK, entries)
}

func (h *APIHandler) HandleGetSportSchedule(w http.ResponseWriter, r *http.Request) {
	sport, ok := sportFromPath(w, r)
	if !ok {
		return
	}
	if !validateSportCompetition(w, r, sport) {
		return
	}
	compID := r.PathValue("compId")
	season := r.URL.Query().Get("season")
	schedule, err := h.Service.GetMatchSchedule(r.Context(), compID, season)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	WriteJSON(w, http.StatusOK, schedule)
}

func (h *APIHandler) HandleGetSportMatch(w http.ResponseWriter, r *http.Request) {
	sport, ok := sportFromPath(w, r)
	if !ok {
		return
	}
	if !validateSportCompetition(w, r, sport) {
		return
	}
	compID := r.PathValue("compId")
	matchID := r.PathValue("matchId")
	match, err := h.Service.GetMatch(r.Context(), compID, matchID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	WriteJSON(w, http.StatusOK, match)
}

func (h *APIHandler) HandleGetSportScoringSystem(w http.ResponseWriter, r *http.Request) {
	sport, ok := sportFromPath(w, r)
	if !ok {
		return
	}
	system, err := h.Service.GetScoringSystemForSport(r.Context(), sport)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			http.Error(w, fmt.Sprintf("No scoring configuration for sport: %s", sport), http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	WriteJSON(w, http.StatusOK, system)
}

func (h *APIHandler) HandleGetSportBasketballGames(w http.ResponseWriter, r *http.Request) {
	sport, ok := sportFromPath(w, r)
	if !ok {
		return
	}
	if !validateSportCompetition(w, r, sport) {
		return
	}
	compID := r.PathValue("compId")
	games, err := h.Service.GetBasketballGames(r.Context(), compID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	WriteJSON(w, http.StatusOK, games)
}
