package fcf

import (
	"context"
	"fmt"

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

	content, err := a.client.GetHTML(ctx, competitionURL, "")
	if err != nil {
		return nil, fmt.Errorf(
			"failed to fetch competition page: %w",
			err,
		)
	}

	competition, err := ParseCompetition(competitionURL, content)
	if err != nil {
		return nil, fmt.Errorf(
			"failed to parse competition page: %w",
			err,
		)
	}

	phases, err := ParsePhases(competitionURL, content)
	if err != nil {
		return nil, fmt.Errorf(
			"failed to parse phases: %w",
			err,
		)
	}

	return &canonical.Result{
		Competition: competition,
		Phases:      phases,
	}, nil
}
