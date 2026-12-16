package integrations

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type WeatherResult struct {
	Temperature float64 `json:"temperature"`
	WindSpeed   float64 `json:"wind_speed"`
	Condition   string  `json:"condition"`
}

type openMeteoResponse struct {
	CurrentWeather struct {
		Temperature float64 `json:"temperature"`
		WindSpeed   float64 `json:"windspeed"`
		WeatherCode int     `json:"weathercode"`
	} `json:"current_weather"`
}

var weatherCodeMap = map[int]string{
	0: "Cerah", 1: "Cerah berawan sebagian", 2: "Berawan sebagian", 3: "Mendung",
	45: "Berkabut", 48: "Berkabut tebal",
	51: "Gerimis ringan", 53: "Gerimis sedang", 55: "Gerimis lebat",
	61: "Hujan ringan", 63: "Hujan sedang", 65: "Hujan lebat",
	80: "Hujan lokal ringan", 81: "Hujan lokal sedang", 82: "Hujan lokal lebat",
	95: "Badai petir",
}

// GetCurrentWeather membaca cuaca terkini dari Open-Meteo (API eksternal, gratis, tanpa key).
func GetCurrentWeather(lat, lon float64) (*WeatherResult, error) {
	url := fmt.Sprintf("https://api.open-meteo.com/v1/forecast?latitude=%f&longitude=%f&current_weather=true", lat, lon)

	client := http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("open-meteo returned status %d", resp.StatusCode)
	}

	var data openMeteoResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, err
	}

	condition, ok := weatherCodeMap[data.CurrentWeather.WeatherCode]
	if !ok {
		condition = "Tidak diketahui"
	}

	return &WeatherResult{
		Temperature: data.CurrentWeather.Temperature,
		WindSpeed:   data.CurrentWeather.WindSpeed,
		Condition:   condition,
	}, nil
}
