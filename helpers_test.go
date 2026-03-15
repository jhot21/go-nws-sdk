// helpers_test.go
package nws

import (
	"fmt"
	"net/http"
	"testing"

	"codeberg.org/jhot/go-sdk-base/testutil"
)

func TestGetCurrentConditions(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/geo+json")
		switch r.URL.Path {
		case "/points/38.900000,-77.000000":
			fmt.Fprint(w, `{"id":"","properties":{"gridId":"LWX","gridX":95,"gridY":71,"timeZone":"America/New_York","radarStation":"KLWX"}}`)
		case "/gridpoints/LWX/95,71/stations":
			if r.URL.Query().Get("limit") != "1" {
				t.Errorf("expected limit=1, got %q", r.URL.Query().Get("limit"))
			}
			fmt.Fprint(w, `{"features":[{"properties":{"stationIdentifier":"KDCA","name":"Reagan National","timeZone":"America/New_York"}}]}`)
		case "/stations/KDCA/observations/latest":
			fmt.Fprint(w, `{"properties":{"timestamp":"2026-03-14T18:00:00Z","temperature":{"unitCode":"wmoUnit:degC","value":22.2},"dewpoint":{"unitCode":"wmoUnit:degC","value":10.0},"windDirection":{"unitCode":"wmoUnit:degree_(angle)","value":200},"windSpeed":{"unitCode":"wmoUnit:km_h-1","value":19.0},"precipitationLastHour":{"unitCode":"wmoUnit:mm","value":null}}}`)
		default:
			t.Errorf("unexpected path: %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	c := &Client{client: base}

	station, obs, err := c.GetCurrentConditions(38.9, -77.0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if station.StationIdentifier != "KDCA" {
		t.Errorf("StationIdentifier = %q, want %q", station.StationIdentifier, "KDCA")
	}
	if obs.Temperature.Value == nil || *obs.Temperature.Value != 22.2 {
		t.Errorf("Temperature.Value = %v, want 22.2", obs.Temperature.Value)
	}
}

func TestGetForecastByCoords(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/geo+json")
		switch r.URL.Path {
		case "/points/38.900000,-77.000000":
			fmt.Fprint(w, `{"id":"","properties":{"gridId":"LWX","gridX":95,"gridY":71,"timeZone":"America/New_York","radarStation":"KLWX"}}`)
		case "/gridpoints/LWX/95,71/forecast":
			fmt.Fprint(w, `{"properties":{"updateTime":"2026-03-14T12:00:00Z","units":"us","periods":[]}}`)
		default:
			t.Errorf("unexpected path: %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	c := &Client{client: base}

	f, err := c.GetForecastByCoords(38.9, -77.0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if f.Units != "us" {
		t.Errorf("Units = %q, want %q", f.Units, "us")
	}
}

func TestGetHighLow(t *testing.T) {
	f := HourlyForecast{
		Periods: []HourlyPeriod{
			{Temperature: 70},
			{Temperature: 65},
			{Temperature: 58},
			{Temperature: 72},
		},
	}
	high, low := GetHighLow(f, 4)
	if high != 72 {
		t.Errorf("high = %d, want 72", high)
	}
	if low != 58 {
		t.Errorf("low = %d, want 58", low)
	}

	// hours=0: both return 0
	high, low = GetHighLow(f, 0)
	if high != 0 || low != 0 {
		t.Errorf("GetHighLow(f, 0) = %d, %d; want 0, 0", high, low)
	}

	// hours > len(Periods): clamps to len
	high, low = GetHighLow(f, 100)
	if high != 72 {
		t.Errorf("clamped high = %d, want 72", high)
	}
	if low != 58 {
		t.Errorf("clamped low = %d, want 58", low)
	}
}
