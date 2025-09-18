FROM golang:1.22-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /onvif-virtual .

FROM alpine:3.20
WORKDIR /app
COPY --from=build /onvif-virtual /usr/local/bin/onvif-virtual
COPY config ./config
EXPOSE 8001/tcp
EXPOSE 3702/udp
ENTRYPOINT ["onvif-virtual"]
