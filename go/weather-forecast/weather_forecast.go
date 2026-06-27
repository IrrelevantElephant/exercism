// Package weather provides functionality for forecasting the weather.
package weather

var (
	// CurrentCondition is a variable.
	CurrentCondition string
	// CurrentLocation is a variable.
	CurrentLocation  string
)

// Forecast calculates the forecase for location and condition.
func Forecast(city, condition string) string {
	CurrentLocation, CurrentCondition = city, condition
	return CurrentLocation + " - current weather condition: " + CurrentCondition
}
