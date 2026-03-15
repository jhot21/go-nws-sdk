// alerts_test.go
package nws

import (
	"fmt"
	"net/http"
	"testing"

	"codeberg.org/jhot/go-sdk-base/httpclient"
	"codeberg.org/jhot/go-sdk-base/testutil"
	"github.com/go-resty/resty/v2"
)

func TestGetAlertsByZone_ForwardsRequestOption(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Test-Option") != "sentinel" {
			t.Errorf("expected X-Test-Option header to be forwarded")
		}
		w.Header().Set("Content-Type", "application/geo+json")
		fmt.Fprint(w, alertsJSON)
	}))
	c := &Client{client: base}

	opt := httpclient.RequestOption(func(r *resty.Request) {
		r.SetHeader("X-Test-Option", "sentinel")
	})
	_, err := c.GetAlertsByZone("DCZ001", opt)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

const alertsJSON = `{
	"features": [
		{
			"properties": {
				"id": "urn:oid:2.49.0.1.840.0.abc123",
				"areaDesc": "DC; MD; VA",
				"severity": "Moderate",
				"certainty": "Likely",
				"urgency": "Expected",
				"event": "Winter Storm Watch",
				"headline": "Winter Storm Watch issued March 14",
				"description": "A winter storm watch is in effect.",
				"instruction": "Monitor forecasts.",
				"sent": "2026-03-14T12:00:00Z",
				"effective": "2026-03-14T12:00:00Z",
				"onset": "2026-03-15T00:00:00Z",
				"expires": "2026-03-15T12:00:00Z",
				"ends": null
			}
		}
	]
}`

func TestGetActiveAlerts(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/alerts/active" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/geo+json")
		fmt.Fprint(w, alertsJSON)
	}))
	c := &Client{client: base}

	alerts, err := c.GetActiveAlerts()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(alerts) != 1 {
		t.Fatalf("len(alerts) = %d, want 1", len(alerts))
	}
	a := alerts[0]
	if a.Event != "Winter Storm Watch" {
		t.Errorf("Event = %q, want %q", a.Event, "Winter Storm Watch")
	}
	if a.Headline == nil || *a.Headline != "Winter Storm Watch issued March 14" {
		t.Errorf("Headline = %v, want non-nil", a.Headline)
	}
	if a.Onset == nil {
		t.Errorf("Onset should not be nil")
	}
	if a.Ends != nil {
		t.Errorf("Ends = %v, want nil", a.Ends)
	}
}

func TestGetAlertsByZone(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/alerts/active/zone/DCZ001" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/geo+json")
		fmt.Fprint(w, alertsJSON)
	}))
	c := &Client{client: base}

	alerts, err := c.GetAlertsByZone("DCZ001")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(alerts) != 1 {
		t.Fatalf("len(alerts) = %d, want 1", len(alerts))
	}
}

func TestGetAlertsByZone_BadTimestamp(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/geo+json")
		w.Write([]byte(`{"features":[{"properties":{"id":"wx1","areaDesc":"DC","severity":"Extreme","certainty":"Observed","urgency":"Immediate","event":"Test","headline":null,"description":"desc","instruction":"inst","sent":"NOT-A-DATE","effective":"2024-01-01T12:00:00Z","onset":null,"expires":"2024-01-01T18:00:00Z","ends":null}}]}`))
	}))
	c := &Client{client: base}

	_, err := c.GetAlertsByZone("DCZ001")
	if err == nil {
		t.Fatal("expected error for malformed timestamp, got nil")
	}
}

func TestGetAlertsByArea(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/alerts/active/area/DC" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/geo+json")
		fmt.Fprint(w, alertsJSON)
	}))
	c := &Client{client: base}

	alerts, err := c.GetAlertsByArea("DC")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(alerts) != 1 {
		t.Fatalf("len(alerts) = %d, want 1", len(alerts))
	}
}
