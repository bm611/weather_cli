package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
)

var client = &http.Client{Timeout: 10 * time.Second}

// --- Open-Meteo API types ---

type GeocodingResult struct {
	Name      string  `json:"name"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Country   string  `json:"country"`
}

type GeocodingResponse struct {
	Results []GeocodingResult `json:"results"`
}

type CurrentWeather struct {
	Temperature2m       float64 `json:"temperature_2m"`
	ApparentTemperature float64 `json:"apparent_temperature"`
	WeatherCode         int     `json:"weather_code"`
	WindSpeed10m        float64 `json:"wind_speed_10m"`
}

type HourlyWeather struct {
	Time                []string  `json:"time"`
	Temperature2m       []float64 `json:"temperature_2m"`
	ApparentTemperature []float64 `json:"apparent_temperature"`
	WeatherCode         []int     `json:"weather_code"`
}

type ForecastResponse struct {
	Current  CurrentWeather `json:"current"`
	Hourly   HourlyWeather  `json:"hourly"`
	Timezone string         `json:"timezone"`
}

var weatherCodes = map[int]string{
	0: "Clear", 1: "Mainly clear", 2: "Partly cloudy", 3: "Overcast",
	45: "Foggy", 48: "Rime fog", 51: "Drizzle", 53: "Drizzle", 55: "Dense drizzle",
	56: "Freezing drizzle", 57: "Freezing drizzle", 61: "Rain", 63: "Rain", 65: "Heavy rain",
	66: "Freezing rain", 67: "Freezing rain", 71: "Snow", 73: "Snow", 75: "Heavy snow",
	77: "Snow grains", 80: "Showers", 81: "Showers", 82: "Heavy showers",
	85: "Snow showers", 86: "Heavy snow showers", 95: "Thunderstorm",
	96: "Thunderstorm", 99: "Thunderstorm",
}

func weatherDescription(code int) string {
	if d, ok := weatherCodes[code]; ok {
		return d
	}
	return "Unknown"
}

func weatherIcon(code int) string {
	switch {
	case code == 0:
		return "\u2600\uFE0F"
	case code <= 2:
		return "\u26C5"
	case code == 3:
		return "\u2601\uFE0F"
	case code == 45 || code == 48:
		return "\U0001F32B"
	case code >= 51 && code <= 67:
		return "\U0001F327\uFE0F"
	case code >= 71 && code <= 77:
		return "\U0001F328\uFE0F"
	case code >= 80 && code <= 82:
		return "\U0001F327\uFE0F"
	case code >= 85 && code <= 86:
		return "\U0001F328\uFE0F"
	case code >= 95:
		return "\u26C8\uFE0F"
	default:
		return "\u2753"
	}
}

func getJSON(url string, target any) error {
	res, err := client.Get(url)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return fmt.Errorf("API returned status %d", res.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(target) // 1 MB limit
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: weather <city>")
		os.Exit(1)
	}
	location := strings.Join(os.Args[1:], " ")

	var geo GeocodingResponse
	if err := getJSON(
		fmt.Sprintf("https://geocoding-api.open-meteo.com/v1/search?name=%s&count=1", url.QueryEscape(location)),
		&geo,
	); err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
	if len(geo.Results) == 0 {
		fmt.Println("City not found:", location)
		os.Exit(1)
	}

	city := geo.Results[0]
	now := time.Now()
	startHour := now.UTC().Format("2006-01-02T15:00")
	endHour := now.UTC().Format("2006-01-02") + "T23:00"

	var forecast ForecastResponse
	if err := getJSON(
		fmt.Sprintf("https://api.open-meteo.com/v1/forecast?latitude=%.4f&longitude=%.4f&current=temperature_2m,apparent_temperature,weather_code,wind_speed_10m&hourly=temperature_2m,apparent_temperature,weather_code&timezone=auto&start_hour=%s&end_hour=%s", city.Latitude, city.Longitude, startHour, endHour),
		&forecast,
	); err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}

	cur := forecast.Current
	icon := weatherIcon(cur.WeatherCode)

	tz, _ := time.LoadLocation(forecast.Timezone)
	if tz == nil {
		tz = time.UTC
	}
	localTime := now.In(tz)

	// Styles
	bold := lipgloss.NewStyle().Bold(true).Render
	dim := lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#6B7280", Dark: "#676E95"}).Render
	warm := lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#C62800", Dark: "#FFCB6B"}).Render
	cold := lipgloss.AdaptiveColor{Light: "#1565C0", Dark: "#82AAFF"}
	coldStyle := lipgloss.NewStyle().Foreground(cold).Render
	accent := lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#1A6B8A", Dark: "#89DDFF"}).Render
	warn := lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#C62828", Dark: "#FF5370"}).Render

	// Current
	fmt.Printf("\n  %s  %s, %s\n", icon, bold(city.Name), bold(city.Country))
	fmt.Printf("  %s   %s\n", dim(localTime.Format("Mon 15:04 MST")), weatherDescription(cur.WeatherCode))
	fmt.Printf("  %s %s  ", dim("Temp"), warm(fmt.Sprintf("%.0f\u00B0C", cur.Temperature2m)))

	diff := cur.ApparentTemperature - cur.Temperature2m
	feelsTag := ""
	if diff < -2 {
		feelsTag = " " + warn("\u2193")
	} else if diff > 2 {
		feelsTag = " " + warn("\u2191")
	}
	fmt.Printf("%s %s%s  %s %s\n\n", dim("Feels"), coldStyle(fmt.Sprintf("%.0f\u00B0C", cur.ApparentTemperature)), feelsTag, dim("Wind"), fmt.Sprintf("%.0f km/h", cur.WindSpeed10m))

	// Hourly
	fmt.Println(accent("  Time   Condition          Temp  Feels"))
	fmt.Println(dim("  \u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500"))

	for i, t := range forecast.Hourly.Time {
		hourTime, err := time.Parse("2006-01-02T15:04", t)
		if err != nil || hourTime.Before(now.Truncate(time.Hour)) {
			continue
		}
		hIcon := weatherIcon(forecast.Hourly.WeatherCode[i])
		hDesc := weatherDescription(forecast.Hourly.WeatherCode[i])
		hTemp := warm(fmt.Sprintf("%4.0f\u00B0", forecast.Hourly.Temperature2m[i]))
		hFeels := coldStyle(fmt.Sprintf("%4.0f\u00B0", forecast.Hourly.ApparentTemperature[i]))
		fmt.Printf("  %s  %s %-18s %s  %s\n", hourTime.Format("15:04"), hIcon, hDesc, hTemp, hFeels)
	}
	fmt.Println()
}
