// points.go
package nws

import (
	"fmt"
	"path"

	"codeberg.org/jhot/go-sdk-base/httpclient"
)

// GetPoint resolves a lat/lon coordinate to an NWS grid point.
// Returns a Point with grid information needed to fetch forecasts and observations.
func (c *Client) GetPoint(lat, lon float64, opts ...httpclient.RequestOption) (Point, error) {
	var raw struct {
		ID         string `json:"id"`
		Properties struct {
			GridId       string `json:"gridId"`
			GridX        int    `json:"gridX"`
			GridY        int    `json:"gridY"`
			TimeZone     string `json:"timeZone"`
			RadarStation string `json:"radarStation"`
			ForecastZone string `json:"forecastZone"`
		} `json:"properties"`
	}
	apiPath := fmt.Sprintf("points/%.4f,%.4f", lat, lon)
	if err := c.client.Get(apiPath, &raw, opts...); err != nil {
		return Point{}, err
	}
	return Point{
		ID:           raw.ID,
		GridID:       raw.Properties.GridId,
		GridX:        raw.Properties.GridX,
		GridY:        raw.Properties.GridY,
		Lat:          lat,
		Lon:          lon,
		TimeZone:     raw.Properties.TimeZone,
		RadarStation: raw.Properties.RadarStation,
		ForecastZone: path.Base(raw.Properties.ForecastZone),
	}, nil
}
