# Test images. Downloads are fixed versions, verified by checksum; nothing comes from the host but this repo.
#   light   herdr-core and Python: everything that doesn't need more
FROM ubuntu:26.04@sha256:a8417def3fc37c2d8cf513fe69ef871d415a45a27847779fae461c5047710edd AS base
RUN apt-get update -qq && DEBIAN_FRONTEND=noninteractive apt-get install -y -qq --no-install-recommends \
    ca-certificates curl procps python3 >/dev/null && rm -rf /var/lib/apt/lists/*
COPY tests/env/fetch /usr/local/bin/fetch

FROM base AS core
ARG CORE=0.1.23
RUN fetch https://releases.herdr.dev/core/$CORE/herdr-core-linux-x86_64.tar.gz c2779a183d8dae5183e08a3492b7fcb24e95d5da26386428365a884a9c02066d \
          https://releases.herdr.dev/core/$CORE/herdr-core-linux-aarch64.tar.gz 7ea2d4a3ed1d5b8b93331f72666aabf6e219dc73c1791a84ab4ff4a6ef93483d /tmp/core.tgz \
    && mkdir /tmp/core && tar -xzf /tmp/core.tgz -C /tmp/core && install -m 755 "$(find /tmp/core -name herdr-core -type f)" /usr/local/bin/herdr-core \
    && ln -s herdr-core /usr/local/bin/hc && rm -rf /tmp/core* && useradd -m -s /bin/bash dev
ENV TREE_TEST_CONTAINER=1 PYTHONDONTWRITEBYTECODE=1

FROM core AS light
COPY . /repo
USER dev
WORKDIR /repo/tests
ENTRYPOINT ["env/run-parallel"]
