FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/materialscout ./cmd/server
FROM alpine:3.20
WORKDIR /app
RUN adduser -D appuser
COPY --from=build /out/materialscout /app/materialscout
COPY migrations /app/migrations
USER appuser
EXPOSE 8080
CMD ["/app/materialscout"]
