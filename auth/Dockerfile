# syntax=docker/dockerfile:1

FROM golang:1.25-alpine AS build
WORKDIR /src
COPY . .
ENV CGO_ENABLED=0 GOFLAGS=-mod=vendor
RUN go build -trimpath -ldflags="-s -w" -o /out/auth-svc ./cmd/grpc \
 && go build -trimpath -ldflags="-s -w" -o /out/auth-svc-seed ./cmd/seed

FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata \
 && addgroup -S autoaction && adduser -S -G autoaction -h /app autoaction
WORKDIR /app
COPY --from=build /out/auth-svc /out/auth-svc-seed /usr/local/bin/
# Viper reads config/yaml/<MODE|default>.yaml from disk relative to CWD.
COPY --chown=autoaction:autoaction config/yaml ./config/yaml
USER autoaction
EXPOSE 4001
ENTRYPOINT ["auth-svc"]
