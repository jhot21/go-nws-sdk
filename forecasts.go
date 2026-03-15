// forecasts.go
package nws

import (
	"fmt"

	"codeberg.org/jhot/go-sdk-base/httpclient"
)

type forecastPeriodRaw struct {
	Number           int     `json:"number"`
	Name             string  `json:"name"`
	StartTime        string  `json:"startTime"`
	EndTime          string  `json:"endTime"`
	IsDaytime        bool    `json:"isDaytime"`
	Temperature      int     `json:"temperature"`
	TemperatureUnit  string  `json:"temperatureUnit"`
	TemperatureTrend *string `json:"temperatureTrend"`
	WindSpeed        string  `json:"windSpeed"`
	WindDirection    string  `json:"windDirection"`
	WindGust         *string `json:"windGust"`
	ShortForecast    string  `json:"shortForecast"`
	DetailedForecast string  `json:"detailedForecast"`
	Icon             string  `json:"icon"`
	ProbabilityOfPrecipitation UnitValue `json:"probabilityOfPrecipitation"`
}

type hourlyPeriodRaw struct {
	Number           int       `json:"number"`
	StartTime        string    `json:"startTime"`
	EndTime          string    `json:"endTime"`
	IsDaytime        bool      `json:"isDaytime"`
	Temperature      int       `json:"temperature"`
	ShortForecast    string    `json:"shortForecast"`
	ProbabilityOfPrecipitation UnitValue `json:"probabilityOfPrecipitation"`
	Dewpoint         UnitValue `json:"dewpoint"`
	RelativeHumidity UnitValue `json:"relativeHumidity"`
}

// GetForecast returns the 12-hour gridpoint forecast for the given Point.
// Each period covers day or night (roughly 12 hours).
func (c *Client) GetForecast(p Point, opts ...httpclient.RequestOption) (Forecast, error) {
	var raw struct {
		Properties struct {
			UpdateTime string              `json:"updateTime"`
			Units      string              `json:"units"`
			Periods    []forecastPeriodRaw `json:"periods"`
		} `json:"properties"`
	}
	path := fmt.Sprintf("gridpoints/%s/%d,%d/forecast", p.GridID, p.GridX, p.GridY)
	if err := c.client.Get(path, &raw, opts...); err != nil {
		return Forecast{}, err
	}

	updated, err := parseTime(raw.Properties.UpdateTime)
	if err != nil {
		return Forecast{}, err
	}
	periods := make([]ForecastPeriod, len(raw.Properties.Periods))
	for i, rp := range raw.Properties.Periods {
		startTime, err := parseTime(rp.StartTime)
		if err != nil {
			return Forecast{}, err
		}
		endTime, err := parseTime(rp.EndTime)
		if err != nil {
			return Forecast{}, err
		}
		periods[i] = ForecastPeriod{
			Number:           rp.Number,
			Name:             rp.Name,
			StartTime:        startTime,
			EndTime:          endTime,
			IsDaytime:        rp.IsDaytime,
			Temperature:      rp.Temperature,
			TemperatureUnit:  rp.TemperatureUnit,
			TemperatureTrend: derefString(rp.TemperatureTrend),
			WindSpeed:        rp.WindSpeed,
			WindDirection:    rp.WindDirection,
			WindGust:         derefString(rp.WindGust),
			ShortForecast:    rp.ShortForecast,
			DetailedForecast: rp.DetailedForecast,
			Icon:             rp.Icon,
			ProbabilityOfPrecipitation: rp.ProbabilityOfPrecipitation,
		}
	}
	return Forecast{Updated: updated, Units: raw.Properties.Units, Periods: periods}, nil
}

// GetHourlyForecast returns the hourly gridpoint forecast for the given Point.
func (c *Client) GetHourlyForecast(p Point, opts ...httpclient.RequestOption) (HourlyForecast, error) {
	var raw struct {
		Properties struct {
			UpdateTime string            `json:"updateTime"`
			Units      string            `json:"units"`
			Periods    []hourlyPeriodRaw `json:"periods"`
		} `json:"properties"`
	}
	path := fmt.Sprintf("gridpoints/%s/%d,%d/forecast/hourly", p.GridID, p.GridX, p.GridY)
	if err := c.client.Get(path, &raw, opts...); err != nil {
		return HourlyForecast{}, err
	}

	updated, err := parseTime(raw.Properties.UpdateTime)
	if err != nil {
		return HourlyForecast{}, err
	}
	periods := make([]HourlyPeriod, len(raw.Properties.Periods))
	for i, rp := range raw.Properties.Periods {
		startTime, err := parseTime(rp.StartTime)
		if err != nil {
			return HourlyForecast{}, err
		}
		endTime, err := parseTime(rp.EndTime)
		if err != nil {
			return HourlyForecast{}, err
		}
		periods[i] = HourlyPeriod{
			Number:                     rp.Number,
			StartTime:                  startTime,
			EndTime:                    endTime,
			IsDaytime:                  rp.IsDaytime,
			Temperature:                rp.Temperature,
			ShortForecast:              rp.ShortForecast,
			ProbabilityOfPrecipitation: rp.ProbabilityOfPrecipitation,
			// Note: NWS JSON key is "dewpoint" (lowercase p); Go convention capitalizes to DewPoint.
			DewPoint:                   rp.Dewpoint,
			RelativeHumidity:           rp.RelativeHumidity,
		}
	}
	return HourlyForecast{Updated: updated, Units: raw.Properties.Units, Periods: periods}, nil
}
