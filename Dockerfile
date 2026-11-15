# Imagen mínima para ejecutar odoo-mcp por stdio (MCP).
# Uso: docker run -i --rm -v ~/.config/odoo-mcp:/config:ro IMAGE -config /config/config.toml

FROM golang:1.26-alpine AS build
RUN apk add --no-cache ca-certificates git
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG VERSION=dev
RUN V="${VERSION#v}" && CGO_ENABLED=0 go build -ldflags="-s -w -X main.serverVersion=${V}" -o /odoo-mcp .

FROM alpine:3.21
RUN apk add --no-cache ca-certificates
COPY --from=build /odoo-mcp /usr/local/bin/odoo-mcp
USER nobody
ENTRYPOINT ["/usr/local/bin/odoo-mcp"]
