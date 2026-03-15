// radar.go
package nws

import (
	"fmt"

	"codeberg.org/jhot/go-sdk-base/httpclient"
)

// GetRadarStations returns all NWS radar stations.
// Note: radar endpoints have empty schemas in the OpenAPI spec;
// fields are sourced from live API inspection and may need adjustment.
func (c *Client) GetRadarStations(opts ...httpclient.RequestOption) ([]RadarStation, error) {
	var raw struct {
		Features []struct {
			Properties struct {
				StationIdentifier string `json:"stationIdentifier"`
				Name              string `json:"name"`
				StationType       string `json:"stationType"`
			} `json:"properties"`
		} `json:"features"`
	}
	if err := c.client.Get("radar/stations", &raw, opts...); err != nil {
		return nil, err
	}
	stations := make([]RadarStation, len(raw.Features))
	for i, f := range raw.Features {
		stations[i] = RadarStation{
			StationIdentifier: f.Properties.StationIdentifier,
			Name:              f.Properties.Name,
			StationType:       f.Properties.StationType,
		}
	}
	return stations, nil
}

// GetRadarStation returns a single NWS radar station by ID (e.g. "KLWX").
func (c *Client) GetRadarStation(stationID string, opts ...httpclient.RequestOption) (RadarStation, error) {
	var raw struct {
		Properties struct {
			StationIdentifier string `json:"stationIdentifier"`
			Name              string `json:"name"`
			StationType       string `json:"stationType"`
		} `json:"properties"`
	}
	path := fmt.Sprintf("radar/stations/%s", stationID)
	if err := c.client.Get(path, &raw, opts...); err != nil {
		return RadarStation{}, err
	}
	return RadarStation{
		StationIdentifier: raw.Properties.StationIdentifier,
		Name:              raw.Properties.Name,
		StationType:       raw.Properties.StationType,
	}, nil
}
