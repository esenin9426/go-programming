# Образ для GoReleaser: бинарник уже собран, его остаётся только положить.
# TARGETPLATFORM подставляет docker buildx (linux/amd64 или linux/arm64).
FROM scratch
ARG TARGETPLATFORM
COPY ${TARGETPLATFORM}/dupfind /dupfind
ENTRYPOINT ["/dupfind"]
