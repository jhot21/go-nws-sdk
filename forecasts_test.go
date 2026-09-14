// forecasts_test.go
package nws

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/jhot21/go-sdk-base/testutil"
)

func TestGetForecast(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/gridpoints/LWX/95,71/forecast" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/geo+json")
		fmt.Fprint(w, `{
			"properties": {
				"updateTime": "2026-03-14T12:00:00Z",
				"units": "us",
				"periods": [
					{
						"number": 1,
						"name": "Tonight",
						"startTime": "2026-03-14T18:00:00-05:00",
						"endTime": "2026-03-15T06:00:00-05:00",
						"isDaytime": false,
						"temperature": 58,
						"temperatureUnit": "F",
						"temperatureTrend": null,
						"windSpeed": "5 mph",
						"windDirection": "S",
						"windGust": null,
						"shortForecast": "Partly Cloudy",
						"detailedForecast": "Partly cloudy with a low of 58F.",
						"icon": "https://api.weather.gov/icons/land/night/few?size=medium",
						"probabilityOfPrecipitation": {"unitCode": "wmoUnit:percent", "value": null}
					}
				]
			}
		}`)
	}))
	c := &Client{client: base}
	p := Point{GridID: "LWX", GridX: 95, GridY: 71}

	f, err := c.GetForecast(p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	wantUpdated := time.Date(2026, 3, 14, 12, 0, 0, 0, time.UTC)
	if !f.Updated.Equal(wantUpdated) {
		t.Errorf("Updated = %v, want %v", f.Updated, wantUpdated)
	}
	if len(f.Periods) != 1 {
		t.Fatalf("len(Periods) = %d, want 1", len(f.Periods))
	}
	period := f.Periods[0]
	if period.Name != "Tonight" {
		t.Errorf("Name = %q, want %q", period.Name, "Tonight")
	}
	if period.Temperature != 58 {
		t.Errorf("Temperature = %d, want 58", period.Temperature)
	}
	if period.ShortForecast != "Partly Cloudy" {
		t.Errorf("ShortForecast = %q, want %q", period.ShortForecast, "Partly Cloudy")
	}
}

func TestGetHourlyForecast(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/gridpoints/LWX/95,71/forecast/hourly" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/geo+json")
		fmt.Fprint(w, `{
			"properties": {
				"updateTime": "2026-03-14T12:00:00Z",
				"units": "us",
				"periods": [
					{
						"number": 1,
						"startTime": "2026-03-14T18:00:00-05:00",
						"endTime": "2026-03-14T19:00:00-05:00",
						"isDaytime": false,
						"temperature": 62,
						"shortForecast": "Clear",
						"probabilityOfPrecipitation": {"unitCode": "wmoUnit:percent", "value": 0},
						"dewpoint": {"unitCode": "wmoUnit:degC", "value": 10.5},
						"relativeHumidity": {"unitCode": "wmoUnit:percent", "value": 55}
					}
				]
			}
		}`)
	}))
	c := &Client{client: base}
	p := Point{GridID: "LWX", GridX: 95, GridY: 71}

	f, err := c.GetHourlyForecast(p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(f.Periods) != 1 {
		t.Fatalf("len(Periods) = %d, want 1", len(f.Periods))
	}
	if f.Periods[0].Temperature != 62 {
		t.Errorf("Temperature = %d, want 62", f.Periods[0].Temperature)
	}
}
