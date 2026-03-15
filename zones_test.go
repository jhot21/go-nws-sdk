// zones_test.go
package nws

import (
	"fmt"
	"net/http"
	"testing"

	"codeberg.org/jhot/go-sdk-base/httpclient"
	"codeberg.org/jhot/go-sdk-base/testutil"
	"github.com/go-resty/resty/v2"
)

func TestGetZone(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/zones/forecast/DCZ001" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/geo+json")
		fmt.Fprint(w, `{
			"properties": {
				"id": "https://api.weather.gov/zones/forecast/DCZ001",
				"name": "Washington DC",
				"type": "public",
				"state": "DC"
			}
		}`)
	}))
	c := &Client{client: base}

	zone, err := c.GetZone(ZoneTypeForecast, "DCZ001")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if zone.Name != "Washington DC" {
		t.Errorf("Name = %q, want %q", zone.Name, "Washington DC")
	}
	if zone.State != "DC" {
		t.Errorf("State = %q, want %q", zone.State, "DC")
	}
}

func TestGetZoneForecast(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/zones/forecast/DCZ001/forecast" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/geo+json")
		fmt.Fprint(w, `{
			"properties": {
				"zone": "https://api.weather.gov/zones/forecast/DCZ001",
				"updated": "2026-03-14T12:00:00Z",
				"periods": [
					{
						"number": 1,
						"name": "Tonight",
						"detailedForecast": "Partly cloudy with a low of 58F."
					}
				]
			}
		}`)
	}))
	c := &Client{client: base}

	zf, err := c.GetZoneForecast(ZoneTypeForecast, "DCZ001")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if zf.Zone != "DCZ001" {
		t.Errorf("Zone = %q, want %q", zf.Zone, "DCZ001")
	}
	if len(zf.Periods) != 1 {
		t.Fatalf("len(Periods) = %d, want 1", len(zf.Periods))
	}
}

func TestGetZone_ForwardsRequestOption(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Test-Option") != "sentinel" {
			t.Errorf("expected X-Test-Option header to be forwarded")
		}
		w.Header().Set("Content-Type", "application/geo+json")
		fmt.Fprint(w, `{
			"properties": {
				"id": "https://api.weather.gov/zones/forecast/DCZ001",
				"name": "Washington DC",
				"type": "public",
				"state": "DC"
			}
		}`)
	}))
	c := &Client{client: base}

	opt := httpclient.RequestOption(func(r *resty.Request) {
		r.SetHeader("X-Test-Option", "sentinel")
	})
	_, err := c.GetZone(ZoneTypeForecast, "DCZ001", opt)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
