// helpers.go
package nws

import (
	"fmt"
	"math"
)

// GetCurrentConditions is a convenience method that chains GetPoint → GetStations(Limit(1)) → GetLatestObservation.
// Returns the nearest station and the latest observation from that station.
func (c *Client) GetCurrentConditions(lat, lon float64) (ObservationStation, Observation, error) {
	p, err := c.GetPoint(lat, lon)
	if err != nil {
		return ObservationStation{}, Observation{}, err
	}
	stations, err := c.GetStations(p, Limit(1))
	if err != nil {
		return ObservationStation{}, Observation{}, err
	}
	if len(stations) == 0 {
		return ObservationStation{}, Observation{}, fmt.Errorf("no observation stations found for point (%g, %g)", lat, lon)
	}
	obs, err := c.GetLatestObservation(stations[0].StationIdentifier)
	return stations[0], obs, err
}

// GetLatestObservationByPoint returns the nearest observation station and its latest observation for a Point.
// Equivalent to calling GetStations(p, Limit(1)) then GetLatestObservation on the first result.
func (c *Client) GetLatestObservationByPoint(p Point) (ObservationStation, Observation, error) {
	stations, err := c.GetStations(p, Limit(1))
	if err != nil {
		return ObservationStation{}, Observation{}, err
	}
	if len(stations) == 0 {
		return ObservationStation{}, Observation{}, fmt.Errorf("no observation stations found for point %s/%d,%d", p.GridID, p.GridX, p.GridY)
	}
	obs, err := c.GetLatestObservation(stations[0].StationIdentifier)
	return stations[0], obs, err
}

// GetAlertsByPoint returns active alerts for the forecast zone associated with p.
//
// Note: only the forecast zone (e.g., "DCZ001") is queried. County zone alerts
// (e.g., "DCC001") may not be duplicated to the forecast zone and could be missed.
// Use GetAlertsByZone with p.ForecastZone directly, or call GetAlertsByArea with
// the state abbreviation for broader coverage.
func (c *Client) GetAlertsByPoint(p Point) ([]Alert, error) {
	return c.GetAlertsByZone(p.ForecastZone)
}

// CardinalDirection converts a wind direction in degrees to a 16-point compass string (e.g. "NNE", "SW").
// Uses double modulo to safely handle negative values from unusual sensor readings.
func CardinalDirection(degrees float64) string {
	directions := []string{"N", "NNE", "NE", "ENE", "E", "ESE", "SE", "SSE",
		"S", "SSW", "SW", "WSW", "W", "WNW", "NW", "NNW"}
	idx := ((int(math.Round(degrees/22.5)) % 16) + 16) % 16
	return directions[idx]
}

// GetForecastByCoords is a convenience method that chains GetPoint → GetForecast.
func (c *Client) GetForecastByCoords(lat, lon float64) (Forecast, error) {
	p, err := c.GetPoint(lat, lon)
	if err != nil {
		return Forecast{}, err
	}
	return c.GetForecast(p)
}

// GetHourlyForecastByCoords is a convenience method that chains GetPoint → GetHourlyForecast.
func (c *Client) GetHourlyForecastByCoords(lat, lon float64) (HourlyForecast, error) {
	p, err := c.GetPoint(lat, lon)
	if err != nil {
		return HourlyForecast{}, err
	}
	return c.GetHourlyForecast(p)
}
