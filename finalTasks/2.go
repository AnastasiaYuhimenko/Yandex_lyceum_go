package main

import "math"

type WeatherCondition int

const (
	Clear WeatherCondition = iota
	Rain
	HeavyRain
	Snow
)

type WeatherData struct {
	Condition WeatherCondition
	WindSpeed int
}

func GetWeatherMultiplier(weather WeatherData) float64 {
	coff := 1.0
	switch weather.Condition {
	case HeavyRain:
		coff += 0.2
	case Snow:
		coff += 0.15
	case Rain:
		coff += 0.125
	}

	if weather.WindSpeed > 15 {
		coff += 0.1
	}

	return math.Round(coff*1000) / 1000
}
