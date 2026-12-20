# Rep Your Uni in one image: the website is exported as plain files and served
# by the Go server, which also runs the quiz API and live match updates.
# All base images are multi-platform, so this builds on arm64 (Rimbra) and amd64.

FROM node:24-alpine AS web
WORKDIR /web
COPY web/package.json web/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY web/ ./
ENV NEXT_TELEMETRY_DISABLED=1
RUN npm run build

FROM golang:1.26-alpine AS api
WORKDIR /src
COPY api/go.mod api/go.sum ./
RUN go mod download
COPY api/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /bin/ryu ./cmd/api

FROM alpine:3.23
RUN apk add --no-cache ca-certificates && addgroup -S app && adduser -S -G app app
COPY --from=api /bin/ryu /app/ryu
COPY --from=web /web/out /app/web
USER app
ENV PORT=8080 WEB_DIR=/app/web
EXPOSE 8080
CMD ["/app/ryu"]
