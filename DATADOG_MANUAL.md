# Instrumentação Manual com dd-trace-go SDK

**Documentação oficial:** https://docs.datadoghq.com/tracing/trace_collection/library_config/go/

---

## O que é

A instrumentação manual usa a biblioteca `dd-trace-go` importada diretamente no seu código Go. Você controla exatamente **onde** e **como** os spans são criados.

## Como funciona

Você importa o pacote `ddtrace/tracer`, inicializa o tracer no `main()`, e usa pacotes de integração (`contrib/`) ou cria spans manualmente para instrumentar partes específicas da aplicação.

## Vantagens

- **Controle total** — você decide exatamente o que é rastreado
- **Spans customizados** — adicione tags, metadados e lógica de negócio aos spans
- **Granularidade fina** — trace funções específicas, não apenas chamadas HTTP
- **Sem dependência de build tool** — funciona com `go build` padrão

## Limitações

- Requer **modificações no código-fonte**
- Risco de lacunas se você esquecer de instrumentar algo
- Manutenção manual quando adicionar novas dependências

## Pré-requisitos

1. **Datadog Agent** rodando e acessível
2. **Go 1.22+** instalado
3. Biblioteca `dd-trace-go` v2

## Instalação

```bash
go get github.com/DataDog/dd-trace-go/v2/ddtrace/tracer
go get github.com/DataDog/dd-trace-go/v2/contrib/net/http
```

## Conceitos fundamentais

| Conceito | Descrição |
|---|---|
| **Tracer** | Componente global que coleta e envia spans ao Agent |
| **Span** | Uma unidade de trabalho (ex: uma requisição HTTP, uma query SQL) |
| **Trace** | Conjunto de spans conectados que representam uma operação completa |
| **Tags** | Metadados chave-valor anexados a um span |
| **Resource** | Nome do recurso sendo acessado (ex: `GET /weather`) |

## Configuração via variáveis de ambiente

```bash
# Obrigatórias para Unified Service Tagging
export DD_ENV="production"
export DD_SERVICE="meuclima"
export DD_VERSION="1.0.0"

# Conexão com o Agent
export DD_AGENT_HOST="localhost"
export DD_TRACE_AGENT_PORT="8126"

# Opcionais
export DD_TRACE_ENABLED="true"           # Habilitar/desabilitar tracing
export DD_TRACE_DEBUG="false"            # Logs de debug do tracer
export DD_TRACE_STARTUP_LOGS="true"      # Log de configuração na inicialização
export DD_RUNTIME_METRICS_ENABLED="true" # Métricas de runtime (goroutines, heap, GC)
export DD_TRACE_RATE_LIMIT="100"         # Max spans por segundo
export DD_TRACE_PROPAGATION_STYLE="datadog,tracecontext,baggage"
```

---

## Aplicando ao MeuClima

Aqui o código **precisa ser modificado**. Abaixo, cada arquivo com as alterações necessárias.

### `main.go` — Inicializar e encerrar o tracer

As mudanças são: importar `ddtrace/tracer` e adicionar `tracer.Start()` / `defer tracer.Stop()` no início do `main()`.

```go
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/fatih/color"
	"github.com/DataDog/dd-trace-go/v2/ddtrace/tracer"

	"meuclima/api"
	"meuclima/models"
)

func main() {
	// Inicializar o tracer Datadog.
	// Lê DD_ENV, DD_SERVICE, DD_VERSION das variáveis de ambiente.
	tracer.Start(
		tracer.WithService("meuclima"),
		tracer.WithEnv(os.Getenv("DD_ENV")),
		tracer.WithServiceVersion("1.0.0"),
	)
	defer tracer.Stop()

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

// weatherEmoji, capitalize e printWeather permanecem iguais ao original
```

### `api/client.go` — Instrumentar a chamada HTTP com spans

As mudanças são: usar `ddhttp.WrapClient` para o HTTP client, criar um span customizado em `FetchWeather`, usar `context` para propagação, e adicionar tags de negócio ao span.

```go
package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/DataDog/dd-trace-go/v2/ddtrace/tracer"
	ddhttp "github.com/DataDog/dd-trace-go/v2/contrib/net/http"

	"meuclima/models"
)

const baseURL = "https://api.openweathermap.org/data/2.5/weather"

type Client struct {
	apiKey     string
	httpClient *http.Client
}

func NewClient(apiKey string) *Client {
	return &Client{
		apiKey: apiKey,
		// WrapClient envolve o http.Client padrão com instrumentação Datadog.
		// Cada requisição feita por este client gera automaticamente um span filho.
		httpClient: ddhttp.WrapClient(
			&http.Client{Timeout: 10 * time.Second},
			ddhttp.RTWithResourceNamer(func(req *http.Request) string {
				return "GET /weather"
			}),
		),
	}
}

func (c *Client) FetchWeather(cidade string) (*models.WeatherResponse, error) {
	// Criar um span customizado para a operação de busca completa.
	// Este span será o pai do span HTTP gerado pelo WrapClient.
	span, ctx := tracer.StartSpanFromContext(
		context.Background(),
		"weather.fetch",
		tracer.Tag("cidade", cidade),
		tracer.Tag("provider", "openweathermap"),
	)
	defer span.Finish()

	params := url.Values{}
	params.Set("q", cidade)
	params.Set("appid", c.apiKey)
	params.Set("units", "metric")
	params.Set("lang", "pt_br")

	fullURL := fmt.Sprintf("%s?%s", baseURL, params.Encode())

	// Criar a request com contexto para propagação do trace.
	// O ctx conecta este span ao span HTTP filho.
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		span.SetTag("error", true)
		return nil, fmt.Errorf("falha ao criar requisição: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		span.SetTag("error", true)
		return nil, fmt.Errorf("falha na requisição HTTP: %w", err)
	}
	defer resp.Body.Close()

	span.SetTag("http.status_code", resp.StatusCode)

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		span.SetTag("error", true)
		return nil, fmt.Errorf("falha ao ler corpo da resposta: %w", err)
	}

	if resp.StatusCode == http.StatusNotFound {
		span.SetTag("error", true)
		span.SetTag("error.message", "cidade não encontrada")
		return nil, fmt.Errorf("cidade '%s' não encontrada", cidade)
	}

	if resp.StatusCode == http.StatusUnauthorized {
		span.SetTag("error", true)
		return nil, fmt.Errorf("API key inválida")
	}

	if resp.StatusCode != http.StatusOK {
		span.SetTag("error", true)
		var errResp models.ErrorResponse
		if json.Unmarshal(body, &errResp) == nil && errResp.Message != "" {
			return nil, fmt.Errorf("erro da API (HTTP %d): %s", resp.StatusCode, errResp.Message)
		}
		return nil, fmt.Errorf("erro inesperado da API (HTTP %d)", resp.StatusCode)
	}

	var weather models.WeatherResponse
	if err := json.Unmarshal(body, &weather); err != nil {
		span.SetTag("error", true)
		return nil, fmt.Errorf("falha ao decodificar JSON: %w", err)
	}

	// Enriquecer o span com dados do resultado para visibilidade no Datadog
	span.SetTag("weather.city", weather.Name)
	span.SetTag("weather.temp", weather.Main.Temp)
	if len(weather.Weather) > 0 {
		span.SetTag("weather.condition", weather.Weather[0].Main)
	}

	return &weather, nil
}
```

### `models/weather.go` — Sem alterações

O pacote de modelos não precisa de instrumentação — são apenas structs de dados.

### Dependências adicionais no `go.mod`

```
require (
    github.com/DataDog/dd-trace-go/v2 v2.x.x
    github.com/fatih/color v1.18.0
)
```

### Execução

```bash
# Instalar as dependências do tracer
go get github.com/DataDog/dd-trace-go/v2/ddtrace/tracer
go get github.com/DataDog/dd-trace-go/v2/contrib/net/http
go mod tidy

# Executar com as variáveis do Datadog
DD_ENV="production" \
DD_SERVICE="meuclima" \
DD_VERSION="1.0.0" \
OPENWEATHER_API_KEY="sua_chave" \
go run . --cidade "São Paulo"
```

### Diagrama de traces gerados

```
[meuclima]                                          (tracer.Start)
  └── weather.fetch                                 (span customizado)
        ├── cidade: "São Paulo"
        ├── provider: openweathermap
        ├── weather.city: "São Paulo"
        ├── weather.temp: 23.0
        ├── weather.condition: "Clear"
        │
        └── GET /weather                            (ddhttp.WrapClient - auto)
              ├── http.method: GET
              ├── http.url: https://api.openweathermap.org/...
              └── http.status_code: 200
```

---

## Comparativo com Orchestrion

| Critério | Orchestrion (Compile-Time) | dd-trace-go (Manual) |
|---|---|---|
| **Esforço inicial** | Baixo — instalar e compilar | Medio — modificar codigo |
| **Cobertura** | Automatica e completa | Depende do que voce instrumenta |
| **Controle** | Limitado (spans genericos) | Total (spans, tags, logica) |
| **Manutencao** | Minima | Continua (novas deps = novo codigo) |
| **CI/CD** | Ideal — basta trocar `go build` | Requer merge de codigo |
| **Spans customizados** | Via comentarios `//dd:span` | Via API programatica |
| **Exploit Prevention (RASP)** | Sim | Nao |
| **Ideal para** | Adocao rapida, visibilidade geral | Controle fino, tags de negocio |

**Recomendacao:** comece com Orchestrion para visibilidade imediata, e adicione instrumentacao manual onde precisar de tags de negocio. As duas abordagens podem coexistir.

---

## Referências

- [Documentação oficial — Library Configuration](https://docs.datadoghq.com/tracing/trace_collection/library_config/go/)
- [dd-trace-go v2 API Docs](https://pkg.go.dev/github.com/DataDog/dd-trace-go/v2)
- [dd-trace-go contrib packages](https://pkg.go.dev/github.com/DataDog/dd-trace-go/v2/contrib)
- [Unified Service Tagging](https://docs.datadoghq.com/getting_started/tagging/unified_service_tagging/)
