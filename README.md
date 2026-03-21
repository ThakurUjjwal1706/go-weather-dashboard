# 🌦️ Weather Web App (Go)

A simple and elegant **weather web application** built using **Golang**, which fetches real-time weather data using the OpenWeather API and displays it in a modern UI.

---

## 🚀 Features

* 🌍 Search weather by city name
* 🌡️ Real-time temperature data (°C)
* 🎨 Clean and responsive UI (HTML + CSS)
* ⚡ Fast Go HTTP server
* 🔗 Integration with OpenWeather API

---

## 🏗️ How It Works

* User enters a city name
* Backend sends request to OpenWeather API
* Weather data is fetched and parsed
* UI dynamically displays city & temperature

---

## 📦 Project Structure

```bash
.
├── main.go        # Backend server & logic
├── go.mod
├── go.sum
```

---

## ⚙️ Setup & Run

### 1️⃣ Clone the repository

```bash
git clone https://github.com/your-username/weather-app-go.git
cd weather-app-go
```

---

### 2️⃣ Run the application

```bash
go run main.go
```

---

### 3️⃣ Open in browser

```
http://localhost:8080/weather/
```

---

## 🔑 API Configuration

This project uses **OpenWeather API**.

Replace your API key inside the code:

```go
ApiKey: "your_api_key_here"
```

---

## 📡 Routes

* `/hello` → Test route
* `/weather/` → Main weather app UI

---

## 🧠 Concepts Used

* HTTP server in Go (`net/http`)
* JSON parsing (`encoding/json`)
* REST API integration
* Dynamic HTML rendering
* Query parameters handling

---

## 🌱 Future Improvements

* 📍 Auto-detect user location
* 🌤️ Weather icons & conditions
* 📊 Forecast (next 5 days)
* 📱 Mobile responsiveness improvements
* 🔐 Move API key to `.env`

---

## 👨‍💻 Author

**Ujjwal Singh**
Backend Developer (Go)

---

## ⭐ Support

If you like this project, give it a ⭐ on GitHub!
