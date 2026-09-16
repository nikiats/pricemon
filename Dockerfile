ARG GO_VERSION=1.27

FROM golang:${GO_VERSION}-alpine AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG SERVICE
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/service ./cmd/${SERVICE}

FROM alpine:3.21

RUN apk add --no-cache ca-certificates wget && adduser -D -u 10001 service

COPY --from=build /out/service /usr/local/bin/service

USER service
EXPOSE 8080

ENTRYPOINT ["service"]
