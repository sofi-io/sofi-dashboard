package fcf

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"

	canonical "github.com/sofi-io/sofi-dashboard/internal/competition"
	"github.com/sofi-io/sofi-dashboard/internal/sources/httpclient"
)

var _ canonical.Discoverer = (*Adapter)(nil)

type Adapter struct {
	client *httpclient.Client
}

func NewAdapter(client *httpclient.Client) *Adapter {
	return &Adapter{
		client: client,
	}
}

func (a *Adapter) DiscoverCompetition(
	ctx context.Context,
	competitionURL string,
	options canonical.DiscoveryOptions,
) (*canonical.Result, error) {
	if a == nil || a.client == nil {
		return nil, fmt.Errorf(
			"FCF adapter client is not initialized",
		)
	}

	parsedURL, err := url.Parse(competitionURL)
	if err != nil {
		return nil, fmt.Errorf(
			"invalid competition URL: %w",
			err,
		)
	}

	competitionID := parsedURL.Query().Get("id")
	if id, err := strconv.Atoi(competitionID); err != nil || id <= 0 {
		return nil, fmt.Errorf(
			"invalid competition ID in URL: %s",
			competitionID,
		)
	}

	competitionEndpoint := apiURL + "?" + url.Values{
		"route":          {"championships"},
		"championshipId": {competitionID},
		"orderBy":        {"campeonato_id"},
		"direction":      {"asc"},
	}.Encode()

	competitionJSON, err := a.client.GetHTML(ctx, competitionEndpoint, competitionURL)
	if err != nil {
		return nil, fmt.Errorf(
			"failed to fetch competition page: %w",
			err,
		)
	}

	competition, err := ParseCompetition(competitionURL, competitionJSON)
	if err != nil {
		return nil, fmt.Errorf(
			"failed to parse competition page: %w",
			err,
		)
	}
	if competition.ExternalID != competitionID {
		return nil, fmt.Errorf("FCF competition ID mismatch")
	}

	phasesEndpoint := apiURL + "?" + url.Values{
		"route":          {"phases"},
		"championshipId": {competitionID},
		"orderBy":        {"fase_id"},
		"direction":      {"ASC"},
	}.Encode()

	phasesJSON, err := a.client.GetHTML(ctx, phasesEndpoint, competitionURL)
	if err != nil {
		return nil, fmt.Errorf(
			"failed to fetch phases page: %w",
			err,
		)
	}

	phases, err := ParsePhases(phasesJSON)
	if err != nil {
		return nil, fmt.Errorf(
			"failed to parse phases: %w",
			err,
		)
	}

	clubs := make([]canonical.Club, 0)
	matches := make([]canonical.Match, 0)

	seenClubs := make(map[string]struct{})
	seenMatches := make(map[string]struct{})

	for _, phase := range phases {

		matchesEndpoint := apiURL + "?" + url.Values{
			"route":        {"games-byRound"},
			"phase":        {phase.ExternalID},
			"championship": {competitionID},
			"orderBy":      {"data_hora"},
			"relation": {
				"homeTeam,awayTeam,round,referee,stadium,broadcastingStation",
			},
		}.Encode()

		matchesJSON, err := a.client.GetHTML(
			ctx,
			matchesEndpoint,
			competitionURL,
		)
		if err != nil {
			return nil, fmt.Errorf(
				"fetch FCF phase %s: %w",
				phase.ExternalID, err,
			)
		}

		var rounds []roundResponse

		if err := json.Unmarshal(
			[]byte(matchesJSON),
			&rounds,
		); err != nil {
			return nil, fmt.Errorf(
				"decode FCF phase %s: %w",
				phase.ExternalID, err,
			)
		}

		phaseClubs, err := ParseClubs(rounds)
		if err != nil {
			return nil, fmt.Errorf("parse FCF clubs: %w", err)
		}

		for _, club := range phaseClubs {
			if _, exists := seenClubs[club.ExternalID]; exists {
				continue
			}

			seenClubs[club.ExternalID] = struct{}{}
			clubs = append(clubs, club)
		}

		phaseMatches, err := ParseMatches(rounds, phase)
		if err != nil {
			return nil, fmt.Errorf("parse FCF matches: %w", err)
		}

		for _, match := range phaseMatches {
			if _, exists := seenMatches[match.ExternalID]; exists {
				continue
			}

			seenMatches[match.ExternalID] = struct{}{}
			matches = append(matches, match)
		}
	}

	return &canonical.Result{
		Competition: competition,
		Clubs:       clubs,
		Phases:      phases,
		Matches:     matches,
		Warnings:    []canonical.Warning{},
	}, nil
}
