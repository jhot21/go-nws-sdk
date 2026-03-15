// alerts.go
package nws

import (
	"fmt"

	"codeberg.org/jhot/go-sdk-base/httpclient"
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

func mapAlert(raw alertRaw) Alert {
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
		Sent:        parseTime(raw.Sent),
		Effective:   parseTime(raw.Effective),
		Onset:       parseTimePtr(raw.Onset),
		Expires:     parseTime(raw.Expires),
		Ends:        parseTimePtr(raw.Ends),
	}
}

func parseAlerts(raw alertCollection) []Alert {
	alerts := make([]Alert, len(raw.Features))
	for i, f := range raw.Features {
		alerts[i] = mapAlert(f.Properties)
	}
	return alerts
}

// GetActiveAlerts returns all currently active weather alerts.
// v1 returns the first page only.
func (c *Client) GetActiveAlerts(opts ...httpclient.RequestOption) ([]Alert, error) {
	var raw alertCollection
	if err := c.client.Get("alerts/active", &raw, opts...); err != nil {
		return nil, err
	}
	return parseAlerts(raw), nil
}

// GetAlertsByZone returns active alerts for a specific NWS zone ID (e.g. "DCZ001").
func (c *Client) GetAlertsByZone(zoneID string) ([]Alert, error) {
	var raw alertCollection
	path := fmt.Sprintf("alerts/active/zone/%s", zoneID)
	if err := c.client.Get(path, &raw); err != nil {
		return nil, err
	}
	return parseAlerts(raw), nil
}

// GetAlertsByArea returns active alerts for a state/territory area code (e.g. "DC", "MD").
func (c *Client) GetAlertsByArea(area string) ([]Alert, error) {
	var raw alertCollection
	path := fmt.Sprintf("alerts/active/area/%s", area)
	if err := c.client.Get(path, &raw); err != nil {
		return nil, err
	}
	return parseAlerts(raw), nil
}
