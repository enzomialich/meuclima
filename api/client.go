package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"meuclima/models"
)

const baseURL = "https://api.openweathermap.org/data/2.5/weather"

// Client encapsula a lógica de comunicação com a API OpenWeatherMap.
type Client struct {
	apiKey     string
	httpClient *http.Client
}

// NewClient cria um novo Client com a API key fornecida.
func NewClient(apiKey string) *Client {
	return &Client{
		apiKey: apiKey,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

//dd:span span.name:weather.fetch
func (c *Client) FetchWeather(cidade string) (*models.WeatherResponse, error) {
	params := url.Values{}
	params.Set("q", cidade)
	params.Set("appid", c.apiKey)
	params.Set("units", "metric")
	params.Set("lang", "pt_br")

	fullURL := fmt.Sprintf("%s?%s", baseURL, params.Encode())

	resp, err := c.httpClient.Get(fullURL)
	if err != nil {
		return nil, fmt.Errorf("falha na requisição HTTP: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("falha ao ler corpo da resposta: %w", err)
	}

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("cidade '%s' não encontrada. Verifique o nome e tente novamente", cidade)
	}

	if resp.StatusCode == http.StatusUnauthorized {
		return nil, fmt.Errorf("API key inválida. Verifique a variável OPENWEATHER_API_KEY")
	}

	if resp.StatusCode != http.StatusOK {
		var errResp models.ErrorResponse
		if json.Unmarshal(body, &errResp) == nil && errResp.Message != "" {
			return nil, fmt.Errorf("erro da API (HTTP %d): %s", resp.StatusCode, errResp.Message)
		}
		return nil, fmt.Errorf("erro inesperado da API (HTTP %d)", resp.StatusCode)
	}

	var weather models.WeatherResponse
	if err := json.Unmarshal(body, &weather); err != nil {
		return nil, fmt.Errorf("falha ao decodificar JSON: %w", err)
	}

	if len(weather.Weather) == 0 {
		return nil, fmt.Errorf("resposta da API não contém dados de clima")
	}

	return &weather, nil
}
