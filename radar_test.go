// radar_test.go
package nws

import (
	"fmt"
	"net/http"
	"testing"

	"codeberg.org/jhot/go-sdk-base/testutil"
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
