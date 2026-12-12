
FROM alpine:3.23.3 AS base

LABEL maintainer="alexandre.costantini@exoalpha.com"

# install updates and tools
RUN apk update && \
  apk add --no-cache bash make rsync gcc g++ musl-dev binutils pkgconfig \
  autoconf automake build-base binutils cmake libgcc libtool linux-headers \
  make bison flex git wget curl zip unzip gzip ca-certificates

FROM base AS dev

# download and install go verion 1.26.11
ENV GO_VERSION=1.26.11
RUN curl -sSLO https://go.dev/dl/go$GO_VERSION.linux-amd64.tar.gz && \
  rm -rf /usr/local/go && tar -C /usr/local -xzf go$GO_VERSION.linux-amd64.tar.gz && \
  rm -rf go$GO_VERSION.linux-amd64.tar.gz
ENV PATH=$PATH:/usr/local/go/bin
ENV CGO_ENABLED=1
ENV GOBIN="/usr/local/go/bin"

FROM dev AS builder
# setup environment
ENV CGO_ENABLED=1
ENV GOFLAGS="-mod=vendor"
WORKDIR /work/src
COPY . .

FROM builder AS build
ARG BUILD_VERSION
RUN BUILD_VERSION=${BUILD_VERSION} make

FROM base
COPY --from=build /work/src/bin /work/runtime/bin
