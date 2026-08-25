FROM golang:1.26
WORKDIR /app
ENV GOPROXY=off GOSUMDB=off
COPY go.mod go.sum ./
COPY vendor ./vendor
COPY . .
RUN go build -mod=vendor -o /app/drydock ./cmd/drydock
EXPOSE 21234
CMD ["/app/drydock"]
