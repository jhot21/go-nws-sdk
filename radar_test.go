// radar_test.go
package nws

import (
	"fmt"
	"net/http"
	"testing"

	"codeberg.org/jhot/go-sdk-base/httpclient"
	"codeberg.org/jhot/go-sdk-base/testutil"
	"github.com/go-resty/resty/v2"
)

func TestGetRadarStations(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/radar/stations" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/geo+json")
		fmt.Fprint(w, `{
			"features": [
				{
					"properties": {
						"stationIdentifier": "KLWX",
						"name": "Sterling, Virginia",
						"stationType": "WSR-88D"
					}
				}
			]
		}`)
	}))
	c := &Client{client: base}

	stations, err := c.GetRadarStations()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(stations) != 1 {
		t.Fatalf("len(stations) = %d, want 1", len(stations))
	}
	if stations[0].StationIdentifier != "KLWX" {
		t.Errorf("StationIdentifier = %q, want %q", stations[0].StationIdentifier, "KLWX")
	}
}

func TestGetRadarStation(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/radar/stations/KLWX" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/geo+json")
		fmt.Fprint(w, `{
			"properties": {
				"stationIdentifier": "KLWX",
				"name": "Sterling, Virginia",
				"stationType": "WSR-88D"
			}
		}`)
	}))
	c := &Client{client: base}

	station, err := c.GetRadarStation("KLWX")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if station.Name != "Sterling, Virginia" {
		t.Errorf("Name = %q, want %q", station.Name, "Sterling, Virginia")
	}
}

func TestGetRadarStations_ForwardsRequestOption(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Test-Option") != "sentinel" {
			t.Errorf("expected X-Test-Option header to be forwarded")
		}
		w.Header().Set("Content-Type", "application/geo+json")
		fmt.Fprint(w, `{
			"features": [
				{
					"properties": {
						"stationIdentifier": "KLWX",
						"name": "Sterling, Virginia",
						"stationType": "WSR-88D"
					}
				}
			]
		}`)
	}))
	c := &Client{client: base}

	opt := httpclient.RequestOption(func(r *resty.Request) {
		r.SetHeader("X-Test-Option", "sentinel")
	})
	_, err := c.GetRadarStations(opt)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
