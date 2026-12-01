package fcf

import (
	"fmt"
	"net/url"

	canonical "github.com/sofi-io/sofi-dashboard/internal/competition"
)

const sourceName = "fcf"

func resolveURL(baseURL string, targetURL string) (string, error) {
	base, err := url.Parse(baseURL)
	if err != nil {
		return "", fmt.Errorf("failed to parse base URL: %v", err)
	}

	target, err := url.Parse(targetURL)
	if err != nil {
		return "", fmt.Errorf("failed to parse target URL: %v", err)
	}

	resolvedURL := base.ResolveReference(target)
	return resolvedURL.String(), nil
}

func ParseCompetition(competitionURL string, rawHTML string) (canonical.Competition, error) {

	return canonical.Competition{}, nil
}

func ParsePhases(competitionURL string, rawHTML string) ([]canonical.Phase, error) {

	return []canonical.Phase{}, nil
}

func ParseClubs(competitionURL string, rawHTML string) ([]canonical.Club, error) {

	return []canonical.Club{}, nil
}

func ParseMatches(phaseURL string, rawHTML string) ([]canonical.Match, error) {

	return []canonical.Match{}, nil
}

func ParseDocuments(matchURL string, rawHTML string) ([]canonical.Document, error) {

	return []canonical.Document{}, nil
}
