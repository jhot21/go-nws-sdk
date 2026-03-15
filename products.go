// products.go
package nws

import (
	"fmt"

	"codeberg.org/jhot/go-sdk-base/httpclient"
)

type productRaw struct {
	ID            string `json:"id"`
	IssuingOffice string `json:"issuingOffice"`
	ProductCode   string `json:"productCode"`
	ProductName   string `json:"productName"`
	IssuanceTime  string `json:"issuanceTime"`
	ProductText   string `json:"productText"`
}

func mapProduct(raw productRaw) (TextProduct, error) {
	issuanceTime, err := parseTime(raw.IssuanceTime)
	if err != nil {
		return TextProduct{}, err
	}
	return TextProduct{
		ID:           raw.ID,
		WFO:          raw.IssuingOffice,
		ProductCode:  raw.ProductCode,
		ProductName:  raw.ProductName,
		IssuanceTime: issuanceTime,
		ProductText:  raw.ProductText,
	}, nil
}

// GetProduct returns a text product by its unique ID.
func (c *Client) GetProduct(productID string, opts ...httpclient.RequestOption) (TextProduct, error) {
	var raw productRaw
	path := fmt.Sprintf("products/%s", productID)
	if err := c.client.Get(path, &raw, opts...); err != nil {
		return TextProduct{}, err
	}
	return mapProduct(raw)
}

// GetLatestProduct returns the most recent product of a given type for a given location.
// typeID is a product code like "AFD". locationID is a WFO ID like "LWX".
func (c *Client) GetLatestProduct(typeID, locationID string, opts ...httpclient.RequestOption) (TextProduct, error) {
	var raw productRaw
	path := fmt.Sprintf("products/types/%s/locations/%s/latest", typeID, locationID)
	if err := c.client.Get(path, &raw, opts...); err != nil {
		return TextProduct{}, err
	}
	return mapProduct(raw)
}

// GetProductTypes returns all available NWS product types.
func (c *Client) GetProductTypes(opts ...httpclient.RequestOption) ([]ProductType, error) {
	var raw struct {
		Graph []struct {
			ProductCode string `json:"productCode"`
			ProductName string `json:"productName"`
		} `json:"@graph"`
	}
	if err := c.client.Get("products/types", &raw, opts...); err != nil {
		return nil, err
	}
	types := make([]ProductType, len(raw.Graph))
	for i, g := range raw.Graph {
		types[i] = ProductType{ProductCode: g.ProductCode, ProductName: g.ProductName}
	}
	return types, nil
}
