FROM ubuntu:24.04 AS base

LABEL maintainer="alexandre.costantini@exoalpha.com"

# install updates and tools
RUN apt-get update && \
    apt-get install -y --no-install-recommends \
    bash make gcc g++ \
    build-essential autoconf automake pkg-config bison flex \
    libboost-all-dev libevent-dev libssl-dev libtool ca-certificates \
    git wget curl zip gzip && \
    apt-get clean && \
    rm -rf /var/lib/apt/lists/*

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
WORKDIR /work/src
COPY . .

FROM builder AS build
ARG BUILD_VERSION
RUN BUILD_VERSION=${BUILD_VERSION} make

FROM base
COPY --from=build /work/src/bin /work/runtime/bin
