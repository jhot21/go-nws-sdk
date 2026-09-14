// offices_test.go
package nws

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/go-resty/resty/v2"
	"github.com/jhot21/go-sdk-base/httpclient"
	"github.com/jhot21/go-sdk-base/testutil"
)

func TestGetOffice(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/offices/LWX" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/ld+json")
		fmt.Fprint(w, `{
			"id": "LWX",
			"name": "Baltimore/Washington",
			"address": {
				"addressLocality": "Sterling",
				"addressRegion": "VA"
			},
			"telephone": "703-996-2200"
		}`)
	}))
	c := &Client{client: base}

	office, err := c.GetOffice("LWX")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if office.Name != "Baltimore/Washington" {
		t.Errorf("Name = %q, want %q", office.Name, "Baltimore/Washington")
	}
	if office.City != "Sterling" {
		t.Errorf("City = %q, want %q", office.City, "Sterling")
	}
	if office.State != "VA" {
		t.Errorf("State = %q, want %q", office.State, "VA")
	}
}

func TestGetOfficeHeadlines(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/offices/LWX/headlines" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/ld+json")
		fmt.Fprint(w, `{
			"@graph": [
				{
					"id": "headline-id-1",
					"office": "https://api.weather.gov/offices/LWX",
					"title": "Spring Outlook",
					"summary": "Above normal temperatures expected."
				}
			]
		}`)
	}))
	c := &Client{client: base}

	headlines, err := c.GetOfficeHeadlines("LWX")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(headlines) != 1 {
		t.Fatalf("len(headlines) = %d, want 1", len(headlines))
	}
	h := headlines[0]
	if h.Office != "LWX" {
		t.Errorf("Office = %q, want %q", h.Office, "LWX")
	}
	if h.Summary == nil || *h.Summary != "Above normal temperatures expected." {
		t.Errorf("Summary = %v, want non-nil", h.Summary)
	}
}

func TestGetOffice_ForwardsRequestOption(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Test-Option") != "sentinel" {
			t.Errorf("expected X-Test-Option header to be forwarded")
		}
		w.Header().Set("Content-Type", "application/ld+json")
		fmt.Fprint(w, `{
			"id": "LWX",
			"name": "Baltimore/Washington",
			"address": {
				"addressLocality": "Sterling",
				"addressRegion": "VA"
			},
			"telephone": "703-996-2200"
		}`)
	}))
	c := &Client{client: base}

	opt := httpclient.RequestOption(func(r *resty.Request) {
		r.SetHeader("X-Test-Option", "sentinel")
	})
	_, err := c.GetOffice("LWX", opt)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
