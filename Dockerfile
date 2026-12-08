FROM --platform=$BUILDPLATFORM node:bookworm AS node
ARG VERSION=dev
WORKDIR /src
COPY frontend/ ./frontend/
WORKDIR /src/frontend
RUN npm i -g pnpm && \
    pnpm install --frozen-lockfile && \
    PUBLIC_VERSION="${VERSION}" pnpm run build

FROM --platform=$BUILDPLATFORM golang:alpine AS go
ARG TARGETOS
ARG TARGETARCH
ARG TARGETVARIANT
ARG VERSION=dev
WORKDIR /app
COPY backend/ .
COPY --from=node /src/frontend/build ./pb_public
RUN GOARM=$(echo "${TARGETVARIANT}" | sed 's/v//') \
    CGO_ENABLED=0 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH:-amd64} \
    go build -trimpath -ldflags="-s -w -X github.com/seriousm4x/upsnap/pb.Version=${VERSION}" -o upsnap main.go && \
    chmod +x upsnap

FROM alpine:3
ARG UPSNAP_HTTP_LISTEN=0.0.0.0:8090
ENV UPSNAP_HTTP_LISTEN=${UPSNAP_HTTP_LISTEN} \
    TZ=Asia/Ho_Chi_Minh
RUN apk update && \
    apk add --no-cache tzdata ca-certificates nmap samba samba-common-tools openssh sshpass curl libcap && \
    rm -rf /var/cache/apk/*
RUN addgroup -g 1000 upsnap && \
    adduser -G upsnap -D -H -u 1000 upsnap -s /sbin/nologin
WORKDIR /app
COPY --from=go /app/upsnap upsnap
RUN setcap 'cap_net_raw=+ep' /app/upsnap
LABEL org.opencontainers.image.source="https://github.com/Hong98/upsnap" \
    org.opencontainers.image.url="https://github.com/Hong98/upsnap" \
    org.opencontainers.image.licenses="MIT"
HEALTHCHECK --interval=10s \
    CMD curl -fs "http://${UPSNAP_HTTP_LISTEN}/api/health" || exit 1
CMD ["serve","--http","0.0.0.0:8090"]
ENTRYPOINT ["/app/upsnap"]
