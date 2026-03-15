// points_test.go
package nws

import (
	"fmt"
	"net/http"
	"testing"

	"codeberg.org/jhot/go-sdk-base/testutil"
)

func TestGetPoint(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/points/38.900000,-77.000000" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/geo+json")
		fmt.Fprint(w, `{
			"id": "https://api.weather.gov/points/38.9,-77.0",
			"properties": {
				"gridId": "LWX",
				"gridX": 95,
				"gridY": 71,
				"timeZone": "America/New_York",
				"radarStation": "KLWX"
			}
		}`)
	}))
	c := &Client{client: base}

	p, err := c.GetPoint(38.9, -77.0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.GridID != "LWX" {
		t.Errorf("GridID = %q, want %q", p.GridID, "LWX")
	}
	if p.GridX != 95 {
		t.Errorf("GridX = %d, want 95", p.GridX)
	}
	if p.GridY != 71 {
		t.Errorf("GridY = %d, want 71", p.GridY)
	}
	if p.TimeZone != "America/New_York" {
		t.Errorf("TimeZone = %q, want %q", p.TimeZone, "America/New_York")
	}
	if p.Lat != 38.9 {
		t.Errorf("Lat = %g, want 38.9", p.Lat)
	}
	if p.Lon != -77.0 {
		t.Errorf("Lon = %g, want -77.0", p.Lon)
	}
}
