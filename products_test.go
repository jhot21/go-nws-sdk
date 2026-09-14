// products_test.go
package nws

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/jhot21/go-sdk-base/httpclient"
	"github.com/jhot21/go-sdk-base/testutil"
	"github.com/go-resty/resty/v2"
)

func TestGetProduct(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/products/some-product-id" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/ld+json")
		fmt.Fprint(w, `{
			"id": "some-product-id",
			"issuingOffice": "LWX",
			"productCode": "AFD",
			"productName": "Area Forecast Discussion",
			"issuanceTime": "2026-03-14T12:00:00Z",
			"productText": "Synopsis: Clear skies expected."
		}`)
	}))
	c := &Client{client: base}

	product, err := c.GetProduct("some-product-id")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if product.WFO != "LWX" {
		t.Errorf("WFO = %q, want %q", product.WFO, "LWX")
	}
	if product.ProductCode != "AFD" {
		t.Errorf("ProductCode = %q, want %q", product.ProductCode, "AFD")
	}
	if product.ProductText != "Synopsis: Clear skies expected." {
		t.Errorf("ProductText = %q", product.ProductText)
	}
}

func TestGetProductTypes(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/products/types" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/ld+json")
		fmt.Fprint(w, `{
			"@graph": [
				{"productCode": "AFD", "productName": "Area Forecast Discussion"},
				{"productCode": "HWO", "productName": "Hazardous Weather Outlook"}
			]
		}`)
	}))
	c := &Client{client: base}

	types, err := c.GetProductTypes()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(types) != 2 {
		t.Fatalf("len(types) = %d, want 2", len(types))
	}
	if types[0].ProductCode != "AFD" {
		t.Errorf("ProductCode = %q, want %q", types[0].ProductCode, "AFD")
	}
}

func TestGetLatestProduct(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/products/types/AFD/locations/LWX/latest" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/ld+json")
		fmt.Fprint(w, `{
			"id": "latest-id",
			"issuingOffice": "LWX",
			"productCode": "AFD",
			"productName": "Area Forecast Discussion",
			"issuanceTime": "2026-03-14T18:00:00Z",
			"productText": "Latest forecast."
		}`)
	}))
	c := &Client{client: base}

	product, err := c.GetLatestProduct("AFD", "LWX")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if product.ProductCode != "AFD" {
		t.Errorf("ProductCode = %q, want %q", product.ProductCode, "AFD")
	}
}

func TestGetProductTypes_ForwardsRequestOption(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Test-Option") != "sentinel" {
			t.Errorf("expected X-Test-Option header to be forwarded")
		}
		w.Header().Set("Content-Type", "application/ld+json")
		fmt.Fprint(w, `{
			"@graph": [
				{"productCode": "AFD", "productName": "Area Forecast Discussion"}
			]
		}`)
	}))
	c := &Client{client: base}

	opt := httpclient.RequestOption(func(r *resty.Request) {
		r.SetHeader("X-Test-Option", "sentinel")
	})
	_, err := c.GetProductTypes(opt)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
