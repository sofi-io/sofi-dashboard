package sources

import (
	"fmt"
	"strings"

	canonical "github.com/sofi-io/sofi-dashboard/internal/competition"

	"github.com/sofi-io/sofi-dashboard/internal/sources/httpclient"

	"github.com/sofi-io/sofi-dashboard/internal/sources/cbf"
	"github.com/sofi-io/sofi-dashboard/internal/sources/fbf"
	"github.com/sofi-io/sofi-dashboard/internal/sources/fcf"
	"github.com/sofi-io/sofi-dashboard/internal/sources/fpf"
)

func NewDiscoverer(source string) (canonical.Discoverer, error) {
	switch strings.ToLower(strings.TrimSpace(source)) {
	case "cbf":
		client, err := httpclient.NewClient(httpclient.ClientConfig{})
		if err != nil {
			return nil, fmt.Errorf("initialize CBF client: %w", err)
		}

		return cbf.NewAdapter(client), nil

	case "fpf":
		client, err := fpf.NewClient()
		if err != nil {
			return nil, fmt.Errorf("initialize FPF client: %w", err)
		}

		return fpf.NewAdapter(client), nil

	case "fbf":
		client, err := httpclient.NewClient(httpclient.ClientConfig{})
		if err != nil {
			return nil, fmt.Errorf("initialize FBF client: %w", err)
		}

		return fbf.NewAdapter(client), nil

	case "fcf":
		client, err := httpclient.NewClient(httpclient.ClientConfig{})
		if err != nil {
			return nil, fmt.Errorf("initialize FCF client: %w", err)
		}

		return fcf.NewAdapter(client), nil

	default:
		return nil, fmt.Errorf(
			"unsupported discovery source: %q",
			source,
		)
	}
}
