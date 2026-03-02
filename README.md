# MeuClima - CLI de Previsão do Tempo

Ferramenta de linha de comando em Go que busca dados meteorológicos em tempo real da API OpenWeatherMap.

```
  ☀️ Clima em São Paulo ☀️
  ─────────────────────────────────
  🌡️  Temperatura:     23.0°C
  🤔 Sensação Térmica: 23.9°C
  📋 Descrição:        Céu limpo
```

## Uso

```bash
# Via Docker (recomendado — sem dependências locais)
docker run --rm -e OPENWEATHER_API_KEY="sua_chave" meuclima --cidade "São Paulo"
docker run --rm -e OPENWEATHER_API_KEY="sua_chave" meuclima -c London

# Via Go local
export OPENWEATHER_API_KEY="sua_chave"
go run . --cidade "Rio de Janeiro"
```

## Estrutura do Projeto

```
meuclima/
├── main.go          # Ponto de entrada, CLI flags, formatação de saída
├── models/
│   └── weather.go   # Structs de dados da API
├── api/
│   └── client.go    # Lógica de comunicação HTTP com OpenWeatherMap
├── Dockerfile       # Build multi-stage (Alpine)
├── go.mod / go.sum  # Dependências
└── README.md
```

## Instrumentação Datadog APM

A Datadog documenta **duas formas** de instrumentar aplicações Go para enviar traces ao APM. Cada uma está detalhada em seu próprio documento:

- **[Instrumentação Compile-Time (Orchestrion)](DATADOG_ORCHESTRION.md)** — injeta instrumentação durante a compilação, sem tocar no código-fonte
- **[Instrumentação Manual (dd-trace-go SDK)](DATADOG_MANUAL.md)** — você importa a biblioteca e cria spans programaticamente

### Comparativo

| Critério | Orchestrion (Compile-Time) | dd-trace-go (Manual) |
|---|---|---|
| **Modificação no código** | Nenhuma | Sim — importar tracer, criar spans |
| **Esforço inicial** | Baixo — instalar e compilar | Médio — alterar código existente |
| **Cobertura de tracing** | Automática e completa (código + deps + stdlib) | Apenas o que você instrumenta |
| **Controle sobre spans** | Limitado (spans genéricos) | Total (tags customizadas, lógica de negócio) |
| **Manutenção** | Mínima — novas integrações vêm com updates | Contínua — nova dependência = novo código |
| **Integração CI/CD** | Ideal — basta trocar `go build` por `orchestrion go build` | Requer merge de código de instrumentação |
| **Spans customizados** | Via comentários `//dd:span` | Via API programática (`tracer.StartSpanFromContext`) |
| **Exploit Prevention (RASP)** | Sim (exclusivo) | Não |
| **Tags de negócio** | Não (apenas metadados HTTP/DB genéricos) | Sim (ex: `weather.temp`, `cidade`, `provider`) |
| **Profiling contínuo** | Incluso (`DD_PROFILING_ENABLED=true`) | Requer setup separado |

### Qual escolher para o MeuClima?

O MeuClima é uma **CLI simples com uma única chamada HTTP externa**. Para este cenário:

**Orchestrion é a escolha mais adequada**, porque:

1. **Simplicidade** — não exige alterar nenhum dos três arquivos do projeto
2. **Cobertura suficiente** — a chamada `net/http` ao OpenWeatherMap é instrumentada automaticamente com método, URL e status code
3. **Custo zero de manutenção** — se amanhã adicionarmos cache com Redis ou um banco de dados, o Orchestrion instrumenta automaticamente
4. **Ideal para CLI** — o overhead de compilação é insignificante para uma ferramenta de linha de comando

**Quando usar a instrumentação manual neste projeto?**

Apenas se você precisar de **tags de negócio nos spans**, como:
- Nome da cidade consultada (`cidade: "São Paulo"`)
- Temperatura retornada (`weather.temp: 23.0`)
- Condição climática (`weather.condition: "Clear"`)
- Provedor de dados (`provider: "openweathermap"`)

Nesse caso, a recomendação é **combinar as duas**: use Orchestrion para cobertura base e adicione spans manuais pontuais onde precisar de dados de negócio.
