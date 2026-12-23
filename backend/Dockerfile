FROM golang:1.27-alpine AS build
WORKDIR /app
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/api ./cmd/api

FROM alpine:3.24
RUN adduser -D -H appuser
WORKDIR /app
COPY --from=build /bin/api /app/api
EXPOSE 8080
USER appuser
CMD ["/app/api"]
