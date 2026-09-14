// alerts.go
package nws

import (
	"fmt"

	"github.com/jhot21/go-sdk-base/httpclient"
)

type alertRaw struct {
	ID          string  `json:"id"`
	AreaDesc    string  `json:"areaDesc"`
	Severity    string  `json:"severity"`
	Certainty   string  `json:"certainty"`
	Urgency     string  `json:"urgency"`
	Event       string  `json:"event"`
	Headline    *string `json:"headline"`
	Description string  `json:"description"`
	Instruction string  `json:"instruction"`
	Sent        string  `json:"sent"`
	Effective   string  `json:"effective"`
	Onset       *string `json:"onset"`
	Expires     string  `json:"expires"`
	Ends        *string `json:"ends"`
}

type alertCollection struct {
	Features []struct {
		Properties alertRaw `json:"properties"`
	} `json:"features"`
}

func mapAlert(raw alertRaw) (Alert, error) {
	sent, err := parseTime(raw.Sent)
	if err != nil {
		return Alert{}, err
	}
	effective, err := parseTime(raw.Effective)
	if err != nil {
		return Alert{}, err
	}
	expires, err := parseTime(raw.Expires)
	if err != nil {
		return Alert{}, err
	}
	return Alert{
		ID:          raw.ID,
		AreaDesc:    raw.AreaDesc,
		Severity:    raw.Severity,
		Certainty:   raw.Certainty,
		Urgency:     raw.Urgency,
		Event:       raw.Event,
		Headline:    raw.Headline,
		Description: raw.Description,
		Instruction: raw.Instruction,
		Sent:        sent,
		Effective:   effective,
		Onset:       parseTimePtr(raw.Onset),
		Expires:     expires,
		Ends:        parseTimePtr(raw.Ends),
	}, nil
}

func parseAlerts(raw alertCollection) ([]Alert, error) {
	alerts := make([]Alert, len(raw.Features))
	for i, f := range raw.Features {
		a, err := mapAlert(f.Properties)
		if err != nil {
			return nil, err
		}
		alerts[i] = a
	}
	return alerts, nil
}

// GetActiveAlerts returns currently active weather alerts.
//
// Note: only the first page of results is returned. During high-activity events,
// hundreds of alerts may be active nationally. There is no way to detect truncation
// in the current API. For complete results, use GetAlertsByZone or GetAlertsByArea
// with a known zone or state identifier.
func (c *Client) GetActiveAlerts(opts ...httpclient.RequestOption) ([]Alert, error) {
	var raw alertCollection
	if err := c.client.Get("alerts/active", &raw, opts...); err != nil {
		return nil, err
	}
	return parseAlerts(raw)
}

// GetAlertsByZone returns active alerts for a specific NWS zone ID (e.g. "DCZ001").
func (c *Client) GetAlertsByZone(zoneID string, opts ...httpclient.RequestOption) ([]Alert, error) {
	var raw alertCollection
	path := fmt.Sprintf("alerts/active/zone/%s", zoneID)
	if err := c.client.Get(path, &raw, opts...); err != nil {
		return nil, err
	}
	return parseAlerts(raw)
}

// GetAlertsByArea returns active alerts for a state/territory area code (e.g. "DC", "MD").
func (c *Client) GetAlertsByArea(area string, opts ...httpclient.RequestOption) ([]Alert, error) {
	var raw alertCollection
	path := fmt.Sprintf("alerts/active/area/%s", area)
	if err := c.client.Get(path, &raw, opts...); err != nil {
		return nil, err
	}
	return parseAlerts(raw)
}
