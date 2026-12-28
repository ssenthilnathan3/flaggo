FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /out/flaggo ./cmd/flaggo

FROM alpine:3.21
RUN apk add --no-cache ca-certificates && addgroup -S flaggo && adduser -S -G flaggo flaggo
COPY --from=build /out/flaggo /usr/local/bin/flaggo
USER flaggo
EXPOSE 8090
ENTRYPOINT ["flaggo"]
