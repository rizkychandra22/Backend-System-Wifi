FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /backend-api-wifi .

FROM alpine:3.21
RUN apk add --no-cache tzdata ca-certificates || true
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /backend-api-wifi /backend-api-wifi
EXPOSE 8080
ENTRYPOINT ["/backend-api-wifi"]
