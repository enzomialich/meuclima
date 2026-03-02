# Instrumentação Compile-Time com Orchestrion

**Documentação oficial:** https://docs.datadoghq.com/tracing/trace_collection/dd_libraries/go?tab=compiletimeinstrumentation

---

## O que é

O [Orchestrion](https://github.com/DataDog/orchestrion) é uma ferramenta da Datadog que **injeta instrumentação automaticamente durante a compilação** do seu programa Go. Você não precisa alterar uma única linha de código-fonte.

## Como funciona

O Orchestrion age como um wrapper do compilador Go. Quando você compila com `orchestrion go build`, ele analisa o AST (Abstract Syntax Tree) do seu código e de todas as dependências, inserindo automaticamente:

- Spans para chamadas `net/http` (client e server)
- Spans para `database/sql`, gRPC, Redis, Kafka, etc.
- Propagação de contexto de trace entre serviços
- Profiling contínuo (se habilitado via `DD_PROFILING_ENABLED=true`)

## Vantagens

- **Zero mudanças no código-fonte** — ideal para integrar via CI/CD
- **Cobertura máxima** — instrumenta seu código E todas as dependências, incluindo a stdlib
- **Exploit Prevention (RASP)** — recurso exclusivo desta abordagem
- **Simples de manter** — atualizações do Orchestrion trazem novas integrações automaticamente

## Limitações

- Requer as duas versões mais recentes do Go runtime
- Projetos devem usar Go Modules
- Tempo de compilação ligeiramente maior

## Pré-requisitos

1. **Datadog Agent** rodando e acessível (localhost:8126 por padrão)
2. **Go 1.22+** instalado
3. **Orchestrion** instalado

## Instalação

```bash
# 1. Instalar o Orchestrion
go install github.com/DataDog/orchestrion@latest

# 2. Garantir que o GOBIN está no PATH
export PATH="$(go env GOPATH)/bin:$PATH"

# 3. Registrar o Orchestrion no projeto (gera orchestrion.tool.go)
cd /caminho/do/projeto
orchestrion pin

# 4. Commitar as mudanças
git add go.mod go.sum orchestrion.tool.go
git commit -m "chore: enable orchestrion"
```

## Como compilar e executar

Existem três formas equivalentes de usar o Orchestrion:

```bash
# Opção A: Prefixar com orchestrion
orchestrion go build -o meuclima .
orchestrion go run .

# Opção B: Usar -toolexec
go build -toolexec="orchestrion toolexec" -o meuclima .
go run -toolexec="orchestrion toolexec" .

# Opção C: Definir via GOFLAGS (útil em CI/CD)
export GOFLAGS="${GOFLAGS} '-toolexec=orchestrion toolexec'"
go build -o meuclima .
go run .
```

## Configuração via variáveis de ambiente (runtime)

Nenhuma mudança no código. Toda a configuração é feita por variáveis de ambiente quando o binário roda:

```bash
export DD_ENV="production"          # Ambiente
export DD_SERVICE="meuclima"        # Nome do serviço no Datadog
export DD_VERSION="1.0.0"           # Versão da aplicação
export DD_AGENT_HOST="localhost"    # Host do Datadog Agent
export DD_TRACE_AGENT_PORT="8126"  # Porta do Datadog Agent
export DD_PROFILING_ENABLED="true" # Habilitar profiling contínuo (opcional)
```

## Spans customizados (opcional)

Mesmo sem modificar o código de produção, você pode anotar funções com diretivas de comentário para criar spans adicionais:

```go
//dd:span operation_name:fetch_weather
func (c *Client) FetchWeather(cidade string) (*models.WeatherResponse, error) {
    // O Orchestrion automaticamente cria um span para esta função
    // ...
}
```

Se a função retorna `error`, erros são automaticamente anexados ao span.

---

## Aplicando ao MeuClima

**Nenhuma alteração no código-fonte é necessária.** Os arquivos `main.go`, `api/client.go` e `models/weather.go` permanecem exatamente como estão.

O que muda é apenas o processo de build e as variáveis de ambiente:

```bash
# 1. Instalar e registrar o Orchestrion (uma vez)
go install github.com/DataDog/orchestrion@latest
orchestrion pin

# 2. Compilar com Orchestrion
orchestrion go build -o meuclima .

# 3. Executar com variáveis do Datadog
DD_ENV="production" \
DD_SERVICE="meuclima" \
DD_VERSION="1.0.0" \
OPENWEATHER_API_KEY="sua_chave" \
./meuclima --cidade "São Paulo"
```

### O que o Orchestrion instrumenta automaticamente neste projeto

O Orchestrion detecta que `api/client.go` usa `net/http` e injeta:

- Um **span** para cada `http.Client.Get()` chamada ao OpenWeatherMap
- **Tags** com método HTTP, URL, status code
- **Propagação** de trace context nos headers da requisição

### Dockerfile com Orchestrion

```dockerfile
FROM golang:1.22-alpine AS builder
RUN go install github.com/DataDog/orchestrion@latest
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN orchestrion pin
RUN CGO_ENABLED=0 orchestrion go build -ldflags="-s -w" -o /meuclima .

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
COPY --from=builder /meuclima /usr/local/bin/meuclima
ENTRYPOINT ["meuclima"]
```

### Diagrama de traces gerados

```
[meuclima]
  └── GET https://api.openweathermap.org/data/2.5/weather   (net/http - auto)
        ├── http.method: GET
        ├── http.url: https://api.openweathermap.org/...
        └── http.status_code: 200
```

---

## Referências

- [Documentação oficial — Compile-Time Instrumentation](https://docs.datadoghq.com/tracing/trace_collection/dd_libraries/go?tab=compiletimeinstrumentation)
- [Orchestrion GitHub](https://github.com/DataDog/orchestrion)
- [Unified Service Tagging](https://docs.datadoghq.com/getting_started/tagging/unified_service_tagging/)
