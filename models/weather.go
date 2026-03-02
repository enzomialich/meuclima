package models

// WeatherCondition representa uma condição climática retornada pela API.
type WeatherCondition struct {
	Main        string `json:"main"`
	Description string `json:"description"`
}

// MainData contém os dados principais de temperatura.
type MainData struct {
	Temp      float64 `json:"temp"`
	FeelsLike float64 `json:"feels_like"`
}

// WeatherResponse representa a resposta da API OpenWeatherMap (apenas campos necessários).
type WeatherResponse struct {
	Weather []WeatherCondition `json:"weather"`
	Main    MainData           `json:"main"`
	Name    string             `json:"name"`
	Cod     int                `json:"cod"`
	Message string             `json:"message"`
}

// ErrorResponse representa uma resposta de erro da API.
type ErrorResponse struct {
	Cod     interface{} `json:"cod"`
	Message string      `json:"message"`
}
