FROM golang:1.25-alpine AS build
ARG KVGO_REF=main
RUN apk add --no-cache git
WORKDIR /src
RUN git clone https://github.com/ssenthilnathan3/kvgo.git . && git checkout "$KVGO_REF"
RUN CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /out/kvgo ./cmd/server

FROM alpine:3.21
RUN addgroup -S kvgo && adduser -S -G kvgo kvgo \
    && mkdir -p /data && chown kvgo:kvgo /data
COPY --from=build /out/kvgo /usr/local/bin/kvgo
USER kvgo
ENTRYPOINT ["kvgo"]
