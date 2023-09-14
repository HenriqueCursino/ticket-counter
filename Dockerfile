FROM golang:1.20-alpine3.17 AS build_base

WORKDIR /tmp/app

RUN apk update && apk add ca-certificates git gcc musl-dev librdkafka-dev pkgconf

COPY go.mod .
COPY go.sum .

RUN go mod tidy
RUN go mod vendor

COPY . .

RUN GOOS=linux GOARCH=amd64 CGO_ENABLED=1 go build -tags musl --ldflags "-extldflags -static" -o ./out/main ./app/cmd/main_app.go

FROM alpine:3.17 
RUN apk add ca-certificates

ENV TZ=America/Sao_Paulo

COPY --from=build_base /tmp/app/out/main /app/main

RUN chmod +x /app/main
ENTRYPOINT ["./app/main"]