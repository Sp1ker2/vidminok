FROM golang:1.27-alpine AS engine
WORKDIR /src
COPY server .
RUN GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o /engine/engine.wasm ./cmd/engine && gzip -9n /engine/engine.wasm && cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" /engine/

FROM node:26-alpine AS web
WORKDIR /web
COPY web/package*.json ./
RUN npm ci --no-audit --no-fund
COPY web .
COPY --from=engine /engine src/engine
RUN npm run build

FROM engine AS build
COPY --from=web /web/dist cmd/server/site
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /vidminok ./cmd/server

FROM scratch
COPY --from=build /vidminok /vidminok
USER 65534:65534
EXPOSE 8250
ENTRYPOINT ["/vidminok"]
