# Imagem única de produção: nginx serve o site e repassa /api para a API no mesmo contêiner.
FROM golang:1.27-alpine AS api
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

FROM node:24-alpine AS web
RUN corepack enable
WORKDIR /src/frontend
COPY frontend/package.json frontend/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY design-system /src/design-system
COPY frontend .
RUN pnpm build

# Roda sem root.
FROM nginxinc/nginx-unprivileged:1.30-alpine
COPY --from=api /out/api /app/api
COPY --from=web /src/frontend/dist /usr/share/nginx/html
COPY deploy/nginx.conf.template /etc/nginx/templates/default.conf.template
COPY deploy/start.sh /app/start.sh
# PORT é a porta pública (o Render define a dele); API_PORT é interna.
ENV PORT=8080 API_PORT=3000
EXPOSE 8080
# A base usa SIGQUIT, que o start.sh não trata.
STOPSIGNAL SIGTERM
CMD ["/app/start.sh"]
