ARG GO_VERSION=1.27
FROM golang:${GO_VERSION}-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/pricemon ./cmd/pricemon
FROM alpine:3.21
RUN apk add --no-cache ca-certificates wget && adduser -D -u 10001 service
COPY --from=build /out/pricemon /usr/local/bin/pricemon
USER service
EXPOSE 8080
ENTRYPOINT ["pricemon"]
