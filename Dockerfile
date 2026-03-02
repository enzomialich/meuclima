FROM golang:1.24-alpine AS builder

RUN go install github.com/DataDog/orchestrion@latest

WORKDIR /app
COPY . .
RUN go mod tidy
RUN orchestrion pin
RUN CGO_ENABLED=0 orchestrion go build -ldflags="-s -w" -o /meuclima .

FROM alpine:3.20
RUN apk add --no-cache ca-certificates

ENV DD_SERVICE="meuclima"
ENV DD_ENV="production"
ENV DD_VERSION="1.0.0"
ENV DD_AGENT_HOST="datadog-agent"
ENV DD_TRACE_AGENT_PORT="8126"

LABEL com.datadoghq.tags.service="meuclima"
LABEL com.datadoghq.tags.env="production"
LABEL com.datadoghq.tags.version="1.0.0"

COPY --from=builder /meuclima /usr/local/bin/meuclima
ENTRYPOINT ["meuclima"]
