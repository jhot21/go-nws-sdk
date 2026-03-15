// points.go
package nws

import "fmt"

// GetPoint resolves a lat/lon coordinate to an NWS grid point.
// Returns a Point with grid information needed to fetch forecasts and observations.
func (c *Client) GetPoint(lat, lon float64) (Point, error) {
	var raw struct {
		ID         string `json:"id"`
		Properties struct {
			GridId       string `json:"gridId"`
			GridX        int    `json:"gridX"`
			GridY        int    `json:"gridY"`
			TimeZone     string `json:"timeZone"`
			RadarStation string `json:"radarStation"`
		} `json:"properties"`
	}
	path := fmt.Sprintf("points/%f,%f", lat, lon)
	if err := c.client.Get(path, &raw); err != nil {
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
	}, nil
}
