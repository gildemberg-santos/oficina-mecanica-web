# API a partir da raiz do repositório, para hospedagens sem Root Directory configurado (ex.: Render).
# Mantenha igual a backend/Dockerfile, exceto pelos caminhos de COPY.
FROM golang:1.24-alpine AS build
WORKDIR /app
COPY backend/go.mod backend/go.sum* ./
RUN go mod download
COPY backend .
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/api ./cmd/api

FROM alpine:3.20
RUN adduser -D -H appuser
WORKDIR /app
COPY --from=build /bin/api /app/api
EXPOSE 8080
USER appuser
CMD ["/app/api"]
