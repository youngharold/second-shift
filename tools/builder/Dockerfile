# Compiler for the kernel. Local builds may pass another Debian 13 image as BASE.
ARG BASE=debian:trixie-slim
FROM ${BASE}
USER root
RUN apt-get update \
 && apt-get install -y --no-install-recommends \
      gcc libc6-dev make flex bison bc libssl-dev libelf-dev cpio git xz-utils \
      kmod busybox-static mkbootimg device-tree-compiler patch python3 \
 && rm -rf /var/lib/apt/lists/*
ENTRYPOINT []
WORKDIR /work
