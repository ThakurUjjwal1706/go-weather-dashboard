package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type apiConfigData struct {
	ApiKey string `json:"api_key"`
}

type weatherData struct {
	Name string `json:"name"`
	Main struct {
		Kelvin float64 `json:"temp"`
	} `json:"main"`
}

func loadApiConfig(filename string) (apiConfigData, error) {
	return apiConfigData{ApiKey: "9d39261de717c3e4f538495f2bc6a453"}, nil
}

func hello(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello weather!\n"))
}

func query(city string) (weatherData, error) {
	config, err := loadApiConfig("config.json")
	if err != nil {
		return weatherData{}, err
	}

	resp, err := http.Get("https://api.openweathermap.org/data/2.5/weather?q=" + city + "&appid=" + config.ApiKey + "&units=metric")
	if err != nil {
		return weatherData{}, err
	}
	defer resp.Body.Close()

	var data weatherData
	err = json.NewDecoder(resp.Body).Decode(&data)
	if err != nil {
		return weatherData{}, err
	}
	return data, nil
}

func main() {
	http.HandleFunc("/hello", hello)

	http.HandleFunc("/weather/",
		func(w http.ResponseWriter, r *http.Request) {

			city := r.URL.Query().Get("city")

			var data weatherData
			var err error

			if city != "" {
				data, err = query(city)
				if err != nil {
					http.Error(w, "Failed to query weather data", http.StatusInternalServerError)
					return
				}
			}

			w.Header().Set("Content-Type", "text/html; charset=utf-8")

			result := ""
			if city != "" {
				result = `<div class="city">` + data.Name + `</div>
<div class="temp">` + fmt.Sprintf("%.2f", data.Main.Kelvin) + ` °C</div>`
			}

			html := `
<!DOCTYPE html>
<html>
<head>
<meta charset="UTF-8">
<title>Weather App</title>
<style>
body {
    margin: 0;
    font-family: 'Segoe UI', sans-serif;
    background: linear-gradient(135deg, #74ebd5, #9face6);
    height: 100vh;
    display: flex;
    justify-content: center;
    align-items: center;
    color: #1e293b;
}

.card {
    background: rgba(255,255,255,0.25);
    backdrop-filter: blur(18px);
    padding: 40px;
    border-radius: 20px;
    text-align: center;
    box-shadow: 0 10px 30px rgba(0,0,0,0.2);
    width: 340px;
}

h1 {
    margin-bottom: 20px;
}

input {
    padding: 12px;
    border-radius: 10px;
    border: none;
    width: 70%;
    margin-bottom: 15px;
}

button {
    padding: 12px 18px;
    border: none;
    border-radius: 10px;
    background: #38bdf8;
    color: white;
    cursor: pointer;
}

button:hover {
    background: #0ea5e9;
}

.city {
    font-size: 24px;
    margin-top: 20px;
    font-weight: 600;
}

.temp {
    font-size: 32px;
    margin-top: 10px;
}
</style>
</head>
<body>

<div class="card">
<h1>Weather App</h1>

<form method="GET" action="/weather/">
<input type="text" name="city" placeholder="Enter city..." required>
<br>
<button type="submit">Search</button>
</form>

` + result + `

</div>

</body>
</html>
`

			w.Write([]byte(html))
		})

	http.ListenAndServe(":8080", nil)
}