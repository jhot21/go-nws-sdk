// structs.go
package nws

import (
	"fmt"
	"time"
)

// UnitValue is a typed measurement with a unit code.
// Value is a pointer because NWS sensor readings are nullable.
// json tags are required so UnitValue can be used directly as an unmarshalling target.
type UnitValue struct {
	UnitCode string   `json:"unitCode"`
	Value    *float64 `json:"value"`
}

// CelsiusToFahrenheit converts a Celsius UnitValue to Fahrenheit.
// Returns (0, false) if Value is nil.
func CelsiusToFahrenheit(u UnitValue) (float64, bool) {
	if u.Value == nil {
		return 0, false
	}
	return *u.Value*9/5 + 32, true
}

// UnitValueToCelsius returns the Celsius value from a UnitValue.
// Returns (0, false) if Value is nil.
func UnitValueToCelsius(u UnitValue) (float64, bool) {
	if u.Value == nil {
		return 0, false
	}
	return *u.Value, true
}

// Point is the result of resolving a lat/lon to an NWS grid location.
type Point struct {
	ID           string
	GridID       string // WFO office ID, e.g. "LWX"
	GridX        int
	GridY        int
	// Lat and Lon come from the input coordinates (GeoJSON order is [lon, lat]).
	Lat          float64
	Lon          float64
	TimeZone     string
	RadarStation string
	ForecastZone string // zone ID extracted from URI, e.g. "DCZ001"
}

// WebURL returns the forecast.weather.gov URL for this point.
func (p Point) WebURL() string {
	return fmt.Sprintf("https://forecast.weather.gov/MapClick.php?lat=%g&lon=%g", p.Lat, p.Lon)
}

// ForecastPeriod is one 12-hour period from the NWS gridpoint forecast endpoint.
// Dewpoint and relative humidity are not present in the 12h forecast schema (hourly only).
// TemperatureTrend and WindGust are nullable; empty string means not set.
type ForecastPeriod struct {
	Number           int
	Name             string // e.g. "Tonight", "Saturday"
	StartTime        time.Time
	EndTime          time.Time
	IsDaytime        bool
	Temperature      int
	TemperatureUnit  string
	TemperatureTrend string // empty = not set
	WindSpeed        string
	WindDirection    string
	WindGust         string // empty = not set
	ShortForecast    string
	DetailedForecast string
	Icon             string
	ProbabilityOfPrecipitation UnitValue
}

// Forecast is a 12-hour gridpoint forecast.
type Forecast struct {
	Updated time.Time // mapped from updateTime
	Units   string
	Periods []ForecastPeriod
}

// HourlyPeriod is one period from the NWS hourly forecast endpoint.
type HourlyPeriod struct {
	Number                     int
	StartTime                  time.Time
	EndTime                    time.Time
	IsDaytime                  bool
	Temperature                int
	ProbabilityOfPrecipitation UnitValue
	DewPoint                   UnitValue
	RelativeHumidity           UnitValue
	ShortForecast              string
}

// HourlyForecast is an hourly gridpoint forecast.
type HourlyForecast struct {
	Updated time.Time // mapped from updateTime
	Units   string
	Periods []HourlyPeriod
}

// GetHighLow returns the max and min temperature over the first n periods of an HourlyForecast.
func GetHighLow(f HourlyForecast, hours int) (high, low int) {
	if hours > len(f.Periods) {
		hours = len(f.Periods)
	}
	if hours == 0 {
		return 0, 0
	}
	high = f.Periods[0].Temperature
	low = f.Periods[0].Temperature
	for _, p := range f.Periods[1:hours] {
		if p.Temperature > high {
			high = p.Temperature
		}
		if p.Temperature < low {
			low = p.Temperature
		}
	}
	return high, low
}

// ObservationStation is a weather observation station.
type ObservationStation struct {
	StationIdentifier string
	Name              string
	TimeZone          string
}

// Observation is a single weather observation reading.
type Observation struct {
	Timestamp             time.Time
	Temperature           UnitValue
	DewPoint              UnitValue
	WindDirection         UnitValue
	WindSpeed             UnitValue
	PrecipitationLastHour UnitValue
}

// Alert is a weather alert.
type Alert struct {
	ID          string
	AreaDesc    string
	Severity    string
	Certainty   string
	Urgency     string
	Event       string
	Headline    *string    // nullable in NWS schema
	Description string
	Instruction string
	Sent        time.Time
	Effective   time.Time
	Onset       *time.Time // nullable: not present for immediate-effect alerts
	Expires     time.Time
	Ends        *time.Time // nullable: not present for ongoing watch alerts
}

// RadarStation is a NEXRAD radar station.
// Fields are sourced from live API inspection (radar endpoints have empty OpenAPI schemas).
type RadarStation struct {
	StationIdentifier string
	Name              string
	StationType       string
}

// TextProduct is a text product issued by an NWS office.
type TextProduct struct {
	ID           string
	WFO          string    // mapped from issuingOffice
	ProductCode  string
	ProductName  string
	IssuanceTime time.Time
	ProductText  string
}

// ProductType is a product type entry from /products/types.
type ProductType struct {
	ProductCode string
	ProductName string
}

// Zone is an NWS forecast/county/fire zone.
type Zone struct {
	ID       string
	Name     string
	ZoneType string
	State    string
}

// ZoneForecastPeriod is one period in a zone forecast.
type ZoneForecastPeriod struct {
	Number           int
	Name             string
	DetailedForecast string
}

// ZoneForecast is a zone-level forecast.
type ZoneForecast struct {
	Zone    string // zone ID extracted from URI, e.g. "MDZ013"
	Updated time.Time
	Periods []ZoneForecastPeriod
}

// Office is an NWS forecast office.
// City and State are extracted from the nested address object in the API response.
type Office struct {
	ID    string
	Name  string
	City  string // from address.addressLocality
	State string // from address.addressRegion
	Phone string // from telephone
}

// OfficeHeadline is a headline from an NWS office.
type OfficeHeadline struct {
	ID      string
	Office  string  // office ID extracted from URI, e.g. "LWX"
	Title   string
	Summary *string // nullable in NWS schema
}
