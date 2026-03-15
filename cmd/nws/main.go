// cmd/nws/main.go
package main

import (
	"fmt"
	"math"
	"os"
	"strconv"

	nws "codeberg.org/jhot/go-nws-sdk"
)

const userAgent = "(go-nws-sdk, admin@jhot.me)"

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintf(os.Stderr, "Usage: nws <lat> <lon>\n")
		fmt.Fprintf(os.Stderr, "Example: nws 38.9 -77.0\n")
		os.Exit(1)
	}

	lat, err := strconv.ParseFloat(os.Args[1], 64)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid latitude %q: %v\n", os.Args[1], err)
		os.Exit(1)
	}
	lon, err := strconv.ParseFloat(os.Args[2], 64)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid longitude %q: %v\n", os.Args[2], err)
		os.Exit(1)
	}

	c := nws.New(userAgent)

	// Current conditions
	station, obs, err := c.GetCurrentConditions(lat, lon)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error getting conditions: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("\nCurrent Conditions (%s)\n", station.StationIdentifier)
	if obs.Temperature.Value != nil {
		tempF := nws.CelsiusToFahrenheit(obs.Temperature)
		tempC := nws.UnitValueToCelsius(obs.Temperature)
		fmt.Printf("  Temperature:  %.0f°F (%.1f°C)\n", tempF, tempC)
	}
	if obs.WindSpeed.Value != nil && obs.WindDirection.Value != nil {
		fmt.Printf("  Wind:         %s at %.0f km/h\n", cardinalDirection(*obs.WindDirection.Value), *obs.WindSpeed.Value)
	}
	if obs.DewPoint.Value != nil {
		fmt.Printf("  Dewpoint:     %.0f°F\n", nws.CelsiusToFahrenheit(obs.DewPoint))
	}
	if obs.PrecipitationLastHour.Value != nil {
		fmt.Printf("  Precip (1h):  %.2f mm\n", *obs.PrecipitationLastHour.Value)
	} else {
		fmt.Printf("  Precip (1h):  N/A\n")
	}

	// Forecast
	p, err := c.GetPoint(lat, lon)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error getting point: %v\n", err)
		os.Exit(1)
	}
	forecast, err := c.GetForecast(p)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error getting forecast: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("\nForecast\n")
	for _, period := range forecast.Periods {
		fmt.Printf("  %-20s %s. %d°F\n", period.Name, period.ShortForecast, period.Temperature)
	}

	// Active alerts (best-effort)
	alerts, err := c.GetActiveAlerts(nws.Limit(5))
	if err == nil && len(alerts) > 0 {
		fmt.Printf("\nActive Alerts (showing up to 5)\n")
		for _, a := range alerts {
			headline := a.Event
			if a.Headline != nil {
				headline = *a.Headline
			}
			fmt.Printf("  %s — %s\n", headline, a.AreaDesc)
			fmt.Printf("    Expires: %s\n", a.Expires.Format("Mon Jan 2 3:04 PM MST"))
		}
	}
}

// cardinalDirection converts degrees to a compass direction string.
// Uses double modulo to handle negative values from unusual sensor readings.
func cardinalDirection(degrees float64) string {
	directions := []string{"N", "NNE", "NE", "ENE", "E", "ESE", "SE", "SSE",
		"S", "SSW", "SW", "WSW", "W", "WNW", "NW", "NNW"}
	idx := ((int(math.Round(degrees/22.5)) % 16) + 16) % 16
	return directions[idx]
}
