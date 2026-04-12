package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

type Weather struct {
	CurrentCondition []struct {
		TempC string `json:"temp_C"`
	} `json:"current_condition"`
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter city name: ")
	location, _ := reader.ReadString('\n')
	location = location[:len(location)-1]
	if location == "" {
		fmt.Println("No city provided")
		return
	}
	url := "https://wttr.in/" + location + "?format=j1"
	res, err := http.Get(url)
	if err != nil {
		panic(err)
	}
	defer res.Body.Close()

	if res.StatusCode != 200 {
		panic("Weather API not available")
	}
	body, err := io.ReadAll(res.Body)
	if err != nil {
		panic(err)
	}

	var weather Weather
	err = json.Unmarshal(body, &weather)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Printf("Current temperature in %s: %s°C\n", location, weather.CurrentCondition[0].TempC)
}
