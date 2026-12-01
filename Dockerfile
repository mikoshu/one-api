# syntax=docker/dockerfile:1

FROM --platform=$BUILDPLATFORM node:18 AS builder

ARG BUILD_THEMES="default berry air"

ENV PNPM_HOME="/pnpm"
ENV PATH="$PNPM_HOME:$PATH"
ENV PNPM_STORE_DIR="/pnpm/store"

RUN corepack enable && corepack prepare pnpm@9 --activate

WORKDIR /web
COPY ./web/default/package*.json ./default/
COPY ./web/berry/package*.json ./web/berry/pnpm-lock.yaml ./berry/
COPY ./web/air/package*.json ./air/

RUN --mount=type=cache,id=pnpm-store,target=/pnpm/store,sharing=locked \
    for theme in $BUILD_THEMES; do \
      pnpm --dir "/web/$theme" install --no-frozen-lockfile --shamefully-hoist --store-dir /pnpm/store; \
    done

COPY ./VERSION .
COPY ./web .

RUN mkdir -p /web/build && \
    pids="" && \
    for theme in $BUILD_THEMES; do \
      GENERATE_SOURCEMAP=false DISABLE_ESLINT_PLUGIN='true' REACT_APP_VERSION=$(cat ./VERSION) pnpm --dir "/web/$theme" run build & \
      pids="$pids $!"; \
    done && \
    for pid in $pids; do wait "$pid"; done

FROM golang:alpine AS builder2

RUN apk add --no-cache \
    gcc \
    musl-dev \
    sqlite-dev \
    build-base

ENV GO111MODULE=on \
    CGO_ENABLED=1 \
    GOOS=linux

WORKDIR /build

COPY go.mod go.sum ./
RUN --mount=type=cache,id=go-mod,target=/go/pkg/mod \
    go mod download

COPY . .
COPY --from=builder /web/build ./web/build

RUN --mount=type=cache,id=go-mod,target=/go/pkg/mod \
    --mount=type=cache,id=go-build,target=/root/.cache/go-build \
    go build -trimpath -ldflags "-s -w -X 'github.com/songquanpeng/one-api/common.Version=$(cat VERSION)' -linkmode external -extldflags '-static'" -o one-api

FROM alpine:latest

RUN apk add --no-cache ca-certificates tzdata

COPY --from=builder2 /build/one-api /

EXPOSE 3000
WORKDIR /data
ENTRYPOINT ["/one-api"]
