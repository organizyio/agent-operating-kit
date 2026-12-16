FROM golang:1.22.12-bookworm@sha256:3d699e4d15d0f8f13c9195c0632a16702b8cbdece2955af1c23b37ae5d55a253 AS go

FROM mcr.microsoft.com/devcontainers/python:1-3.12-bookworm@sha256:7876580dc67fd460fd962f004cbeb480027e9bbc0657096f1087db11f9eaff39

USER root
COPY --from=go /usr/local/go /usr/local/go
ENV PATH="/usr/local/go/bin:${PATH}"
# Debian's login profile resets PATH before the adapter runs bash -lc.
RUN printf '%s\n' 'export PATH="/usr/local/go/bin:$PATH"' > /etc/profile.d/native-toolchains.sh
RUN python3 -m pip install --no-cache-dir uv==0.11.7
USER vscode
RUN bash -lc 'go version'
