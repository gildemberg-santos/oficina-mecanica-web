# ADR 0006 — Contêiner único em produção

**Data:** 2026-12-23 · **Status:** aceito

## Contexto

Em produção, o site e a API eram dois serviços no Render. O rewrite de `/api`, os cabeçalhos de
segurança e os endereços ficavam no painel, fora do repositório e fáceis de divergir.

## Decisão

- O `Dockerfile` da raiz gera uma imagem com o site, o nginx e a API, como no `brocados-lanches`.
- O nginx atende a porta pública e repassa `/api`, `/healthz` e `/readyz` para a API local.
- `deploy/start.sh` inicia os dois processos; se um parar, o contêiner para e o Render o reinicia.
- O contêiner roda sem root.
- Site e API têm a mesma origem, então o CORS fica desligado quando não há origem configurada.
- O Compose continua com dois contêineres e usa o mesmo template do nginx.

## Alternativa descartada

Manter o Static Site: o site abriria mesmo com a API parada, mas a configuração continuaria duplicada.

## Consequências

- No plano gratuito, a tela também espera o serviço acordar.
- Site e API são publicados sempre juntos.
