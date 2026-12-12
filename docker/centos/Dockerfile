
FROM centos:centos7 AS base

LABEL maintainer="alexandre.costantini@exoalpha.com"

# fix yum repos for docker
RUN sed -i 's/mirrorlist/#mirrorlist/g' /etc/yum.repos.d/CentOS-* && \
  sed -i 's|#baseurl=http://mirror.centos.org|baseurl=http://vault.centos.org|g' /etc/yum.repos.d/CentOS-*

# install updates and dev tools
RUN yum -y update && \
  yum -y groupinstall "Development Tools" && \
  yum install -y bash which make gcc g++ autoconf automake \
  flex bison libmpfr libevent-devel zlib-devel openssl-devel \
  boost-devel git wget curl zip gzip && \
  yum clean all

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
