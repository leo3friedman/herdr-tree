FROM golang:1.27 AS build
WORKDIR /repo
COPY go.mod *.go ./
RUN CGO_ENABLED=0 go build -o bin/herdtree .


FROM ubuntu:26.04
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates curl git python3 python3-pytest-xdist

ARG HERDR_CORE=0.1.23
RUN curl -fsSL https://releases.herdr.dev/core/$HERDR_CORE/herdr-core-linux-$(uname -m).tar.gz | tar -xz -C /usr/local/bin herdr-core \
    && ln -s herdr-core /usr/local/bin/hc

COPY . /repo
COPY --from=build /repo/bin /repo/bin
ENV PYTHONPATH=/repo/tests/env
WORKDIR /repo/tests
ENTRYPOINT ["python3", "-m", "pytest", "-n", "auto"]
