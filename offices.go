// offices.go
package nws

import (
	"fmt"
	"path"

	"github.com/jhot21/go-sdk-base/httpclient"
)

// GetOffice returns an NWS forecast office by ID (e.g. "LWX").
func (c *Client) GetOffice(officeID string, opts ...httpclient.RequestOption) (Office, error) {
	var raw struct {
		Name    string `json:"name"`
		Address struct {
			AddressLocality string `json:"addressLocality"`
			AddressRegion   string `json:"addressRegion"`
		} `json:"address"`
		Telephone string `json:"telephone"`
	}
	apiPath := fmt.Sprintf("offices/%s", officeID)
	if err := c.client.Get(apiPath, &raw, opts...); err != nil {
		return Office{}, err
	}
	return Office{
		ID:    officeID,
		Name:  raw.Name,
		City:  raw.Address.AddressLocality,
		State: raw.Address.AddressRegion,
		Phone: raw.Telephone,
	}, nil
}

// GetOfficeHeadlines returns news headlines for an NWS office.
func (c *Client) GetOfficeHeadlines(officeID string, opts ...httpclient.RequestOption) ([]OfficeHeadline, error) {
	var raw struct {
		Graph []struct {
			ID      string  `json:"id"`
			Office  string  `json:"office"`
			Title   string  `json:"title"`
			Summary *string `json:"summary"`
		} `json:"@graph"`
	}
	apiPath := fmt.Sprintf("offices/%s/headlines", officeID)
	if err := c.client.Get(apiPath, &raw, opts...); err != nil {
		return nil, err
	}
	headlines := make([]OfficeHeadline, len(raw.Graph))
	for i, g := range raw.Graph {
		headlines[i] = OfficeHeadline{
			ID:      g.ID,
			Office:  path.Base(g.Office),
			Title:   g.Title,
			Summary: g.Summary,
		}
	}
	return headlines, nil
}
