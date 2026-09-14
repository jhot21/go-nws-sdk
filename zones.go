// zones.go
package nws

import (
	"fmt"
	"path"

	"github.com/jhot21/go-sdk-base/httpclient"
)

// ZoneType identifies the category of NWS forecast zone.
type ZoneType string

const (
	ZoneTypeLand     ZoneType = "land"
	ZoneTypeMarine   ZoneType = "marine"
	ZoneTypeForecast ZoneType = "forecast"
	ZoneTypePublic   ZoneType = "public"
	ZoneTypeCoastal  ZoneType = "coastal"
	ZoneTypeOffshore ZoneType = "offshore"
	ZoneTypeFire     ZoneType = "fire"
	ZoneTypeCounty   ZoneType = "county"
)

// GetZone returns a zone by type and ID.
func (c *Client) GetZone(zoneType ZoneType, zoneID string, opts ...httpclient.RequestOption) (Zone, error) {
	var raw struct {
		Properties struct {
			Name  string `json:"name"`
			Type  string `json:"type"`
			State string `json:"state"`
		} `json:"properties"`
	}
	apiPath := fmt.Sprintf("zones/%s/%s", zoneType, zoneID)
	if err := c.client.Get(apiPath, &raw, opts...); err != nil {
		return Zone{}, err
	}
	return Zone{
		ID:       zoneID,
		Name:     raw.Properties.Name,
		ZoneType: raw.Properties.Type,
		State:    raw.Properties.State,
	}, nil
}

// GetZoneForecast returns the zone-level forecast for a zone.
func (c *Client) GetZoneForecast(zoneType ZoneType, zoneID string, opts ...httpclient.RequestOption) (ZoneForecast, error) {
	var raw struct {
		Properties struct {
			Zone    string `json:"zone"`
			Updated string `json:"updated"`
			Periods []struct {
				Number           int    `json:"number"`
				Name             string `json:"name"`
				DetailedForecast string `json:"detailedForecast"`
			} `json:"periods"`
		} `json:"properties"`
	}
	apiPath := fmt.Sprintf("zones/%s/%s/forecast", zoneType, zoneID)
	if err := c.client.Get(apiPath, &raw, opts...); err != nil {
		return ZoneForecast{}, err
	}

	updated, err := parseTime(raw.Properties.Updated)
	if err != nil {
		return ZoneForecast{}, err
	}
	zoneIDFromURI := path.Base(raw.Properties.Zone)

	periods := make([]ZoneForecastPeriod, len(raw.Properties.Periods))
	for i, p := range raw.Properties.Periods {
		periods[i] = ZoneForecastPeriod{
			Number:           p.Number,
			Name:             p.Name,
			DetailedForecast: p.DetailedForecast,
		}
	}
	return ZoneForecast{
		Zone:    zoneIDFromURI,
		Updated: updated,
		Periods: periods,
	}, nil
}
