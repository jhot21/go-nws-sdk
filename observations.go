// observations.go
package nws

import (
	"fmt"

	"github.com/jhot21/go-sdk-base/httpclient"
)

// observationRaw uses UnitValue directly (which has the required json tags).
type observationRaw struct {
	Timestamp             string    `json:"timestamp"`
	Temperature           UnitValue `json:"temperature"`
	Dewpoint              UnitValue `json:"dewpoint"`
	WindDirection         UnitValue `json:"windDirection"`
	WindSpeed             UnitValue `json:"windSpeed"`
	PrecipitationLastHour UnitValue `json:"precipitationLastHour"`
}

func mapObservation(raw observationRaw) (Observation, error) {
	ts, err := parseTime(raw.Timestamp)
	if err != nil {
		return Observation{}, err
	}
	return Observation{
		Timestamp:             ts,
		Temperature:           raw.Temperature,
		DewPoint:              raw.Dewpoint,
		WindDirection:         raw.WindDirection,
		WindSpeed:             raw.WindSpeed,
		PrecipitationLastHour: raw.PrecipitationLastHour,
	}, nil
}

// GetStations returns the observation stations associated with the given Point.
func (c *Client) GetStations(p Point, opts ...httpclient.RequestOption) ([]ObservationStation, error) {
	var raw struct {
		Features []struct {
			Properties struct {
				StationIdentifier string `json:"stationIdentifier"`
				Name              string `json:"name"`
				TimeZone          string `json:"timeZone"`
			} `json:"properties"`
		} `json:"features"`
	}
	path := fmt.Sprintf("gridpoints/%s/%d,%d/stations", p.GridID, p.GridX, p.GridY)
	if err := c.client.Get(path, &raw, opts...); err != nil {
		return nil, err
	}
	stations := make([]ObservationStation, len(raw.Features))
	for i, f := range raw.Features {
		stations[i] = ObservationStation{
			StationIdentifier: f.Properties.StationIdentifier,
			Name:              f.Properties.Name,
			TimeZone:          f.Properties.TimeZone,
		}
	}
	return stations, nil
}

// GetObservations returns recent observations for a weather station.
//
// Note: only the first page of results is returned. Use Limit to reduce the
// number returned. Pagination is not yet supported.
func (c *Client) GetObservations(stationID string, opts ...httpclient.RequestOption) ([]Observation, error) {
	var raw struct {
		Features []struct {
			Properties observationRaw `json:"properties"`
		} `json:"features"`
	}
	path := fmt.Sprintf("stations/%s/observations", stationID)
	if err := c.client.Get(path, &raw, opts...); err != nil {
		return nil, err
	}
	obs := make([]Observation, len(raw.Features))
	for i, f := range raw.Features {
		o, err := mapObservation(f.Properties)
		if err != nil {
			return nil, err
		}
		obs[i] = o
	}
	return obs, nil
}

// GetLatestObservation returns the most recent observation for a station.
func (c *Client) GetLatestObservation(stationID string, opts ...httpclient.RequestOption) (Observation, error) {
	var raw struct {
		Properties observationRaw `json:"properties"`
	}
	path := fmt.Sprintf("stations/%s/observations/latest", stationID)
	if err := c.client.Get(path, &raw, opts...); err != nil {
		return Observation{}, err
	}
	return mapObservation(raw.Properties)
}
