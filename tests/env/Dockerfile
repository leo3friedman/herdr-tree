# Test images. Herdr is a fixed version; nothing comes from the host but this repo.
#   light   herdr-core and Python: everything that doesn't need more
FROM ubuntu:26.04 AS base
RUN apt-get update -qq && DEBIAN_FRONTEND=noninteractive apt-get install -y -qq --no-install-recommends \
    ca-certificates curl procps python3 >/dev/null && rm -rf /var/lib/apt/lists/*

FROM base AS core
ARG CORE=0.1.23
RUN curl -fsSL https://releases.herdr.dev/core/$CORE/herdr-core-linux-$(uname -m).tar.gz -o /tmp/core.tgz \
    && mkdir /tmp/core && tar -xzf /tmp/core.tgz -C /tmp/core && install -m 755 "$(find /tmp/core -name herdr-core -type f)" /usr/local/bin/herdr-core \
    && ln -s herdr-core /usr/local/bin/hc && rm -rf /tmp/core* && useradd -m -s /bin/bash dev
ENV TREE_TEST_CONTAINER=1 PYTHONDONTWRITEBYTECODE=1

FROM core AS light
COPY . /repo
USER dev
WORKDIR /repo/tests
ENTRYPOINT ["env/run-parallel"]
