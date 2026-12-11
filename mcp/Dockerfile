# Aubadream's local MCP server in a container: what `uvx aubadream-mcp`
# runs, installed once with uv instead of at every start, over stdio.
#
#   docker build -t aubadream-mcp mcp
#   docker run -i --rm -e AUBADREAM_TOKEN -v "$PWD:/work" aubadream-mcp
#
# AUBADREAM_TOKEN is an API token (aubadream.com, Account): the library's
# tools sign in with it. /work is where films are read and written; every
# path a tool takes is relative to it. Rendering runs on the CPU (Mesa's
# llvmpipe, carried by the Linux wheel): no GPU is needed.
# The release writes AUBADREAM_VERSION; https://aubadream.com/docs

FROM ghcr.io/astral-sh/uv:0.13.14 AS uv

FROM python:3.15.3-slim-trixie

ARG AUBADREAM_VERSION=1.2.1

LABEL org.opencontainers.image.title="Aubadream MCP" \
      org.opencontainers.image.description="Aubadream's local MCP server: the library of animation styles and dreams, films rendered in Python, MIDI and voice" \
      org.opencontainers.image.source="https://github.com/Aubadream/Aubadream" \
      org.opencontainers.image.url="https://aubadream.com" \
      org.opencontainers.image.version="${AUBADREAM_VERSION}"

# Fonts for the text cairo draws; the rest ships in the wheels.
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates fonts-dejavu-core \
    && rm -rf /var/lib/apt/lists/*

COPY --from=uv /uv /usr/local/bin/uv

ENV UV_TOOL_DIR=/opt/aubadream \
    UV_TOOL_BIN_DIR=/usr/local/bin \
    UV_PYTHON_DOWNLOADS=never \
    UV_NO_CACHE=1

RUN uv tool install --python /usr/local/bin/python3 "aubadream-mcp==${AUBADREAM_VERSION}" \
    && useradd --create-home --uid 1000 aubadream \
    && mkdir /work \
    && chown aubadream:aubadream /work

USER aubadream
WORKDIR /work

ENTRYPOINT ["aubadream-mcp"]
