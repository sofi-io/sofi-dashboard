package fcf

import (
	"encoding/json"
	"os"
	"testing"

	canonical "github.com/sofi-io/sofi-dashboard/internal/competition"
)

func readFixture(t *testing.T, name string) string {
	t.Helper()

	data, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}

	return string(data)
}

func TestParseCompetition(t *testing.T) {
	result, err := ParseCompetition(
		baseURL+"/2023/campeonato.asp?id=422",
		readFixture(t, "competition.json"),
	)
	if err != nil {
		t.Fatal(err)
	}

	if result.ExternalID != "422" {
		t.Fatalf("unexpected ID: %s", result.ExternalID)
	}

	if result.Season != "2026" {
		t.Fatalf("unexpected season: %s", result.Season)
	}

	if result.Name != "Campeonato Cearense Série A" {
		t.Fatalf("unexpected name: %s", result.Name)
	}
}

func TestParsePhases(t *testing.T) {
	phases, err := ParsePhases(
		readFixture(t, "phases.json"),
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(phases) != 7 {
		t.Fatalf("expected 7 phases, got %d", len(phases))
	}
}

func TestParseClubs(t *testing.T) {
	var rounds []roundResponse

	err := json.Unmarshal(
		[]byte(readFixture(t, "matches.json")),
		&rounds,
	)
	if err != nil {
		t.Fatal(err)
	}

	clubs, err := ParseClubs(rounds)
	if err != nil {
		t.Fatal(err)
	}

	if len(clubs) != 10 {
		t.Fatalf("expected 10 clubs, got %d", len(clubs))
	}
}

func TestParseMatches(t *testing.T) {
	var rounds []roundResponse

	err := json.Unmarshal(
		[]byte(readFixture(t, "matches.json")),
		&rounds,
	)
	if err != nil {
		t.Fatal(err)
	}

	phase := canonical.Phase{
		ExternalID: "730",
		Name:       "Primeira fase",
		Order:      1,
	}

	matches, err := ParseMatches(rounds, phase)
	if err != nil {
		t.Fatal(err)
	}

	if len(matches) != 20 {
		t.Fatalf("expected 20 matches, got %d", len(matches))
	}

	first := matches[0]

	if first.ExternalID != "11833" {
		t.Fatalf("unexpected match ID: %s", first.ExternalID)
	}

	if first.HomeClubExternalID != "66" {
		t.Fatal("unexpected home club")
	}

	if first.AwayClubExternalID != "42" {
		t.Fatal("unexpected away club")
	}

	if first.HomeScore == nil || *first.HomeScore != 0 {
		t.Fatal("unexpected home score")
	}

	if first.AwayScore == nil || *first.AwayScore != 1 {
		t.Fatal("unexpected away score")
	}

	if first.Status != canonical.MatchCompleted {
		t.Fatal("unexpected match status")
	}
}

func TestParseDocuments(t *testing.T) {
	var rounds []roundResponse

	err := json.Unmarshal(
		[]byte(readFixture(t, "matches.json")),
		&rounds,
	)
	if err != nil {
		t.Fatal(err)
	}

	documents, err := ParseDocuments(rounds[0].Games[0])
	if err != nil {
		t.Fatal(err)
	}

	expected := baseURL +
		"/adm/sumulas/imagens/2026/1/bordero_11833.pdf"

	if documents[0].URL != expected {
		t.Fatalf("unexpected document URL: %s", documents[0].URL)
	}

	if documents[0].Type != canonical.DocumentFinancialBulletin {
		t.Fatal("unexpected document type")
	}
}
