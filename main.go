package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
)

// The API returns an array for weather and current_condition.
// We only care about the first element [0].
type WeatherData struct {
	CurrentCondition []struct {
		TempC string `json:"temp_C"`
		Desc  []struct {
			Value string `json:"value"`
		} `json:"weatherDesc"`
	} `json:"current_condition"`
	NearestArea []struct {
		AreaName []struct {
			Value string `json:"value"`
		} `json:"areaName"`
	} `json:"nearest_area"`
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Print("Enter a city name: ")

	if scanner.Scan() {
		city := scanner.Text()

		if city == "" {
			fmt.Println("No city entered. Defaulting to London...")
			city = "London"
		}

		data, err := getWeather(city)

		if err != nil {
			fmt.Printf("❌ Error: Could not get weather for %s. Reason: %v\n", city, err)
		}

		// Extracting data from nested slices
		location := data.NearestArea[0].AreaName[0].Value
		temp := data.CurrentCondition[0].TempC
		condition := data.CurrentCondition[0].Desc[0].Value

		fmt.Printf("📍 Location: %s\n🌡️ Temperature: %s°C\n☁️ Condition: %s\n", location, temp, condition)
	}
}

func getWeather(cityName string) (WeatherData, error) {
	formattedCity := strings.ReplaceAll(cityName, " ", "+")

	// We add ?format=j1 to tell wttr.in to send us JSON instead of a picture
	url := fmt.Sprintf("https://wttr.in/%s?format=j1", formattedCity)

	resp, err := http.Get(url)
	if err != nil {
		return WeatherData{}, err
	}
	defer resp.Body.Close()

	var data WeatherData

	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return WeatherData{}, err
	}

	return data, nil // success return data and 'nil' for the error
}
