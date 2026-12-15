# syntax=docker/dockerfile:1

FROM node:24-slim AS assets
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build

FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app .

FROM alpine:3.22
RUN apk add --no-cache ca-certificates tzdata \
    && adduser -S -D -h /app app
WORKDIR /app
COPY --from=build /out/app /usr/local/bin/app
COPY --from=assets --chown=app /src/public ./public
COPY --chown=app storage ./storage
USER app

ENV APP_ENV=production \
    APP_DEBUG=false \
    SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8000
EXPOSE 8000

HEALTHCHECK --interval=10s --timeout=3s \
    CMD wget -qO- http://127.0.0.1:${SERVER_PORT}/up || exit 1

CMD ["app"]
