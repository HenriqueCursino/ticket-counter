FROM golang:1.20-alpine3.17
EXPOSE 80
ENV PORT 80
ENV HTTP_PORT 80
ENV HTTP_ADDRESS 0.0.0.0
ENV TZ America/Sao_Paulo

SHELL ["/bin/sh", "-c"]

COPY . $GOPATH/api
WORKDIR $GOPATH/api
RUN env GOOS=linux GOARCH=amd64 go build -o /go/api/q2-ticket-counter app/cmd/main_app.go
RUN chmod +x ./q2-ticket-counter

COPY ./entrypoint.sh .
RUN chmod +x ./entrypoint.sh
CMD ./entrypoint.sh
