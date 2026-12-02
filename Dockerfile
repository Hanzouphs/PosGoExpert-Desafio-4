FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /server ./cmd/ordersystem

FROM alpine:3.20
WORKDIR /app
COPY --from=build /server /app/server
COPY cmd/ordersystem/.env /app/.env
COPY migrations /app/migrations
EXPOSE 8000 50051 8080
CMD ["/app/server"]
