package models

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestCompetitionIDRef_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    CompetitionIDRef
		wantErr bool
	}{
		{name: "basketball code", input: `"NBA"`, want: "NBA"},
		{name: "stringified numeric id", input: `"2001"`, want: "2001"},
		{name: "legacy numeric id", input: `2001`, want: "2001"},
		{name: "array rejected", input: `[2001]`, wantErr: true},
		{name: "boolean rejected", input: `true`, wantErr: true},
		{name: "null rejected", input: `null`, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var ref CompetitionIDRef
			err := json.Unmarshal([]byte(tc.input), &ref)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error for %s, got %q", tc.input, ref)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if ref != tc.want {
				t.Errorf("ref = %q, want %q", ref, tc.want)
			}
		})
	}
}

func TestUserCompetitionLeagues_LegacyAndBasketballFiles(t *testing.T) {
	// Legacy football file shape (numeric competitionId) must still load.
	var legacy UserCompetitionLeagues
	if err := json.Unmarshal([]byte(`{"competitionId": 2001, "leagueIds": [1, 2]}`), &legacy); err != nil {
		t.Fatal(err)
	}
	if legacy.CompetitionID != "2001" {
		t.Errorf("CompetitionID = %q, want \"2001\"", legacy.CompetitionID)
	}

	// Basketball virtual competition shape.
	var bb UserCompetitionLeagues
	if err := json.Unmarshal([]byte(`{"competitionId": "NBA", "leagueIds": [0]}`), &bb); err != nil {
		t.Fatal(err)
	}
	if bb.CompetitionID != "NBA" {
		t.Errorf("CompetitionID = %q, want \"NBA\"", bb.CompetitionID)
	}
}

func TestPrediction_WinnerSerialization(t *testing.T) {
	t.Run("football prediction omits winner", func(t *testing.T) {
		p := Prediction{MatchID: 5, HomeScore: 2, AwayScore: 1, ScorerID: 7}
		b, err := json.Marshal(p)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(b), "winner") {
			t.Errorf("football prediction should not serialize winner field: %s", b)
		}
	})

	t.Run("basketball prediction round-trips winner", func(t *testing.T) {
		p := Prediction{MatchID: 401772891, Winner: 14}
		b, err := json.Marshal(p)
		if err != nil {
			t.Fatal(err)
		}
		var back Prediction
		if err := json.Unmarshal(b, &back); err != nil {
			t.Fatal(err)
		}
		if back.Winner != 14 || back.MatchID != 401772891 {
			t.Errorf("round-trip = %+v, want Winner 14 MatchID 401772891", back)
		}
	})

	t.Run("legacy prediction file without winner loads as zero", func(t *testing.T) {
		var p Prediction
		if err := json.Unmarshal([]byte(`{"matchId": 5, "homeScore": 2, "awayScore": 1}`), &p); err != nil {
			t.Fatal(err)
		}
		if p.Winner != 0 {
			t.Errorf("Winner = %d, want 0 for legacy files", p.Winner)
		}
	})
}
