# Imagen mínima para ejecutar odoo-mcp por stdio (MCP).
# Uso (configuración por variables de entorno, ver docs/INSTALL-MCP.md):
#   docker run -i --rm --env-file odoo-mcp.env IMAGE

FROM golang:1.27-alpine AS build
RUN apk add --no-cache ca-certificates git
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG VERSION=dev
RUN V="${VERSION#v}" && CGO_ENABLED=0 go build -ldflags="-s -w -X main.serverVersion=${V}" -o /odoo-mcp .

FROM alpine:3.24
RUN apk add --no-cache ca-certificates git
COPY --from=build /odoo-mcp /usr/local/bin/odoo-mcp
USER nobody
ENTRYPOINT ["/usr/local/bin/odoo-mcp"]
