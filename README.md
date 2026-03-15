# go-nws-sdk

Go SDK for the [api.weather.gov](https://api.weather.gov) (NWS) public API.

## Installation

```bash
go get codeberg.org/jhot/go-nws-sdk
```

## Usage

```go
import nws "codeberg.org/jhot/go-nws-sdk"

c := nws.New("(myapp, contact@example.com)")
```

The NWS API requires a `User-Agent` header identifying your application and a contact email. See the [NWS API documentation](https://www.weather.gov/documentation/services-web-api) for details.

## API

### Points

Resolve a lat/lon to an NWS grid point. Required before calling forecast or station endpoints.

```go
point, err := c.GetPoint(38.9, -77.0)
```

### Forecasts

```go
// 12-hour periods (day/night pairs)
forecast, err := c.GetForecast(point)

// Hourly
hourly, err := c.GetHourlyForecast(point)

// Convenience: resolve point and fetch in one call
forecast, err := c.GetForecastByCoords(38.9, -77.0)
hourly, err  := c.GetHourlyForecastByCoords(38.9, -77.0)
```

### Observations

Starting from a `Point` (recommended for new code):

```go
// Nearest station + latest observation in one call
station, obs, err := c.GetLatestObservationByPoint(point)

// Or get all nearby stations first, then pick one
stations, err := c.GetStations(point)
obs, err      := c.GetLatestObservation(stations[0].StationIdentifier)
obs, err      := c.GetObservations(stations[0].StationIdentifier)
```

Starting from a known station ID:

```go
obs, err := c.GetLatestObservation("KDCA")
obs, err := c.GetObservations("KDCA")
```

Convenience — resolve coordinates directly to conditions:

```go
station, obs, err := c.GetCurrentConditions(38.9, -77.0)
```

### Alerts

Starting from a `Point` (uses the point's forecast zone):

```go
alerts, err := c.GetAlertsByPoint(point)
```

Starting from a known zone or area:

```go
alerts, err := c.GetAlertsByZone("DCZ001")
alerts, err := c.GetAlertsByArea("DC")
```

All active alerts (paginated; v1 returns first page):

```go
alerts, err := c.GetActiveAlerts()
```

### Radar

```go
stations, err := c.GetRadarStations()
station, err  := c.GetRadarStation("KLWX")
```

### Text Products

```go
product, err  := c.GetProduct("some-product-id")
product, err  := c.GetLatestProduct("AFD", "LWX")
types, err    := c.GetProductTypes()
```

### Zones

```go
zone, err     := c.GetZone("forecast", "DCZ001")
forecast, err := c.GetZoneForecast("forecast", "DCZ001")
```

### Offices

```go
office, err    := c.GetOffice("LWX")
headlines, err := c.GetOfficeHeadlines("LWX")
```

## Helpers

```go
// Temperature conversion (NWS observation values are in °C)
fahrenheit := nws.CelsiusToFahrenheit(obs.Temperature)
celsius    := nws.UnitValueToCelsius(obs.Temperature)

// Wind direction degrees → 16-point compass string
dir := nws.CardinalDirection(270.0) // "W"

// High/low temperature over N hours of an hourly forecast
high, low := nws.GetHighLow(hourly, 24)
```

## Request Options

```go
// Limit results (supported on collection endpoints)
stations, err := c.GetStations(point, nws.Limit(3))
alerts, err   := c.GetActiveAlerts(nws.Limit(10))
```

## Error Handling

Non-2xx responses return `*apierror.APIError`:

```go
import (
    "errors"
    "codeberg.org/jhot/go-sdk-base/apierror"
)

_, err := c.GetPoint(0, 0)
var apiErr *apierror.APIError
if errors.As(err, &apiErr) && apiErr.IsNotFound() {
    // coordinates outside NWS coverage (non-US)
}
```

## Example CLI

```bash
go run codeberg.org/jhot/go-nws-sdk/cmd/nws 38.9 -77.0
```

```
Current Conditions (KDCA)
  Temperature:  72°F (22.2°C)
  Wind:         SSW at 19 km/h
  Dewpoint:     58°F
  Precip (1h):  N/A

Forecast
  Tonight              Partly Cloudy. 58°F
  Saturday             Sunny. 78°F
  ...

Active Alerts (showing up to 5)
  Winter Storm Watch — DC; MD; VA
    Expires: Sat Mar 15 6:00 AM EST
```

## Notes

- **No authentication** — the NWS API is public
- **US coverage only** — `GetPoint` returns a 404 for coordinates outside the US
- **Pagination** — collection endpoints return the first page only in v1
