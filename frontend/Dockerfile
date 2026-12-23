# Contexto de build: raiz do repositório (o CSS usa design-system/).
FROM node:24-alpine AS build
RUN corepack enable
WORKDIR /app/frontend
COPY frontend/package.json frontend/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY design-system /app/design-system
COPY frontend .
RUN pnpm build

FROM nginx:1.30-alpine
COPY deploy/nginx.conf.template /etc/nginx/templates/default.conf.template
COPY --from=build /app/frontend/dist /usr/share/nginx/html
ENV PORT=80 API_UPSTREAM=api:8080
EXPOSE 80
