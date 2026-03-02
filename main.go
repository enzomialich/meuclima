package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/fatih/color"

	"meuclima/api"
	"meuclima/models"
)

func main() {
	cidade := flag.String("cidade", "", "Nome da cidade para consultar o clima")
	flag.StringVar(cidade, "c", "", "Nome da cidade (atalho)")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Uso: meuclima --cidade <nome_da_cidade>\n\n")
		fmt.Fprintf(os.Stderr, "Opções:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExemplo:\n")
		fmt.Fprintf(os.Stderr, "  meuclima --cidade \"São Paulo\"\n")
		fmt.Fprintf(os.Stderr, "  meuclima -c London\n")
	}
	flag.Parse()

	if *cidade == "" {
		color.Red("✗ Erro: você precisa informar o nome de uma cidade.\n")
		flag.Usage()
		os.Exit(1)
	}

	apiKey := os.Getenv("OPENWEATHER_API_KEY")
	if apiKey == "" {
		color.Red("✗ Erro: variável de ambiente OPENWEATHER_API_KEY não definida.\n")
		fmt.Fprintln(os.Stderr, "Defina a chave com: export OPENWEATHER_API_KEY=\"sua_chave_aqui\"")
		os.Exit(1)
	}

	client := api.NewClient(apiKey)

	weather, err := client.FetchWeather(*cidade)
	if err != nil {
		color.Red("✗ Erro: %s\n", err)
		os.Exit(1)
	}

	printWeather(weather)
}

func weatherEmoji(condition string) string {
	switch strings.ToLower(condition) {
	case "clear":
		return "☀️"
	case "clouds":
		return "☁️"
	case "rain", "drizzle":
		return "🌧️"
	case "thunderstorm":
		return "⛈️"
	case "snow":
		return "❄️"
	case "mist", "fog", "haze":
		return "🌫️"
	default:
		return "🌡️"
	}
}

func capitalize(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func printWeather(w *models.WeatherResponse) {
	condition := w.Weather[0]
	emoji := weatherEmoji(condition.Main)

	headerColor := color.New(color.FgCyan, color.Bold)
	tempColor := color.New(color.FgYellow, color.Bold)
	descColor := color.New(color.FgGreen)
	labelColor := color.New(color.FgWhite, color.Bold)

	fmt.Println()
	headerColor.Printf("  %s Clima em %s %s\n", emoji, w.Name, emoji)
	fmt.Println("  ─────────────────────────────────")

	labelColor.Print("  🌡️  Temperatura:     ")
	tempColor.Printf("%.1f°C\n", w.Main.Temp)

	labelColor.Print("  🤔 Sensação Térmica: ")
	tempColor.Printf("%.1f°C\n", w.Main.FeelsLike)

	labelColor.Print("  📋 Descrição:        ")
	descColor.Printf("%s\n", capitalize(condition.Description))

	fmt.Println()
}
