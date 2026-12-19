# syntax=docker/dockerfile:1
# Builds any Nexus Commerce Go microservice.
# Usage:
#   docker build -f infrastructure/docker/backend.Dockerfile \
#     --build-arg SERVICE_NAME=api-gateway -t nexus-api-gateway backend

FROM golang:1.26-alpine AS builder

WORKDIR /src

RUN apk add --no-cache ca-certificates

COPY go.work go.work.sum ./
COPY api ./api
COPY pkg ./pkg
COPY services ./services

ARG SERVICE_NAME=api-gateway
RUN cd "services/${SERVICE_NAME}" && \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/service "./cmd/${SERVICE_NAME}"

FROM alpine:3.21 AS runner

RUN apk add --no-cache ca-certificates wget && \
    adduser -D -H -u 10001 -s /sbin/nologin nexus

WORKDIR /app

COPY --from=builder /out/service /app/service
COPY --from=builder /src/api/openapi /app/api/openapi

ENV OPENAPI_FILE=/app/api/openapi/nexus.yaml

USER 10001

ENTRYPOINT ["/app/service"]
