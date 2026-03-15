// observations_test.go
package nws

import (
	"fmt"
	"net/http"
	"testing"

	"codeberg.org/jhot/go-sdk-base/httpclient"
	"codeberg.org/jhot/go-sdk-base/testutil"
	"github.com/go-resty/resty/v2"
)

func TestGetStations(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/gridpoints/LWX/95,71/stations" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/geo+json")
		fmt.Fprint(w, `{
			"features": [
				{
					"properties": {
						"stationIdentifier": "KDCA",
						"name": "Washington DC / Reagan National Airport",
						"timeZone": "America/New_York"
					}
				},
				{
					"properties": {
						"stationIdentifier": "KBWI",
						"name": "Baltimore/Washington International Airport",
						"timeZone": "America/New_York"
					}
				}
			]
		}`)
	}))
	c := &Client{client: base}
	p := Point{GridID: "LWX", GridX: 95, GridY: 71}

	stations, err := c.GetStations(p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(stations) != 2 {
		t.Fatalf("len(stations) = %d, want 2", len(stations))
	}
	if stations[0].StationIdentifier != "KDCA" {
		t.Errorf("StationIdentifier = %q, want %q", stations[0].StationIdentifier, "KDCA")
	}
}

func TestGetLatestObservation(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/stations/KDCA/observations/latest" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/geo+json")
		fmt.Fprint(w, `{
			"properties": {
				"timestamp": "2026-03-14T18:00:00Z",
				"temperature": {"unitCode": "wmoUnit:degC", "value": 22.2},
				"dewpoint": {"unitCode": "wmoUnit:degC", "value": 10.0},
				"windDirection": {"unitCode": "wmoUnit:degree_(angle)", "value": 200},
				"windSpeed": {"unitCode": "wmoUnit:km_h-1", "value": 19.0},
				"precipitationLastHour": {"unitCode": "wmoUnit:mm", "value": null}
			}
		}`)
	}))
	c := &Client{client: base}

	obs, err := c.GetLatestObservation("KDCA")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if obs.Temperature.Value == nil || *obs.Temperature.Value != 22.2 {
		t.Errorf("Temperature.Value = %v, want 22.2", obs.Temperature.Value)
	}
	if obs.PrecipitationLastHour.Value != nil {
		t.Errorf("PrecipitationLastHour.Value = %v, want nil", obs.PrecipitationLastHour.Value)
	}
}

func TestGetObservations(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/stations/KDCA/observations" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/geo+json")
		fmt.Fprint(w, `{
			"features": [
				{
					"properties": {
						"timestamp": "2026-03-14T18:00:00Z",
						"temperature": {"unitCode": "wmoUnit:degC", "value": 22.2},
						"dewpoint": {"unitCode": "wmoUnit:degC", "value": 10.0},
						"windDirection": {"unitCode": "wmoUnit:degree_(angle)", "value": 200},
						"windSpeed": {"unitCode": "wmoUnit:km_h-1", "value": 19.0},
						"precipitationLastHour": {"unitCode": "wmoUnit:mm", "value": null}
					}
				}
			]
		}`)
	}))
	c := &Client{client: base}

	observations, err := c.GetObservations("KDCA")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(observations) != 1 {
		t.Fatalf("len(observations) = %d, want 1", len(observations))
	}
}

func TestGetLatestObservation_ForwardsRequestOption(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Test-Option") != "sentinel" {
			t.Errorf("expected X-Test-Option header to be forwarded")
		}
		w.Header().Set("Content-Type", "application/geo+json")
		fmt.Fprint(w, `{
			"properties": {
				"timestamp": "2026-03-14T18:00:00Z",
				"temperature": {"unitCode": "wmoUnit:degC", "value": 22.2},
				"dewpoint": {"unitCode": "wmoUnit:degC", "value": 10.0},
				"windDirection": {"unitCode": "wmoUnit:degree_(angle)", "value": 200},
				"windSpeed": {"unitCode": "wmoUnit:km_h-1", "value": 19.0},
				"precipitationLastHour": {"unitCode": "wmoUnit:mm", "value": null}
			}
		}`)
	}))
	c := &Client{client: base}

	opt := httpclient.RequestOption(func(r *resty.Request) {
		r.SetHeader("X-Test-Option", "sentinel")
	})
	_, err := c.GetLatestObservation("KDCA", opt)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
