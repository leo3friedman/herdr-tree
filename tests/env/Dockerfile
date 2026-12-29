FROM golang:1.27 AS build
WORKDIR /repo
COPY build go.mod *.go ./
RUN ./build


FROM ubuntu:26.04 AS base
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates curl git python3 python3-pytest-xdist

ARG HERDR_CORE=0.1.23
RUN curl -fsSL https://releases.herdr.dev/core/$HERDR_CORE/herdr-core-linux-$(uname -m).tar.gz | tar -xz -C /usr/local/bin herdr-core \
    && ln -s herdr-core /usr/local/bin/hc

ENV PYTHONPATH=/repo/tests/env


FROM base AS light
COPY . /repo
COPY --from=build /repo/bin /repo/bin
WORKDIR /repo/tests
ENTRYPOINT ["python3", "-m", "pytest", "-n", "auto", "--ignore", "full"]


# Adds SSH, for branches on other machines.
FROM base AS full
RUN apt-get update && apt-get install -y --no-install-recommends openssh-client openssh-server \
    && mkdir -p /run/sshd /root/.ssh && ssh-keygen -t ed25519 -N '' -f /root/.ssh/id_ed25519 \
    && echo 'StrictHostKeyChecking accept-new' >/root/.ssh/config

COPY . /repo
COPY --from=build /repo/bin /repo/bin
WORKDIR /repo/tests/full
ENTRYPOINT ["python3", "-m", "pytest", "-n", "auto"]
