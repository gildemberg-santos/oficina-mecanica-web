# AGENTS.md — Oficina Mecânica Web

**Versão:** 1.0  
**Atualizado em:** 2026-12-04  
**Stack:** Go + Chi · Vue 3 + Vite + TypeScript · MongoDB  
**Aplica-se a:** todo o repositório

> Este arquivo é a fonte de verdade para agentes de código e para quem trabalhar no projeto. Leia inteiro antes de implementar. Em caso de conflito, prevaleça nesta ordem: **1)** este arquivo; **2)** `docs/`; **3)** referências dos projetos `brocados-lanches` e `restaurante-canto-verde`.

---

## 1. Contexto e objetivo

Oficina Mecânica é um sistema de gestão para oficinas mecânicas. O projeto atual (`../oficina-mecanica`) é um **aplicativo Android** (React Native + Expo + SQLite, offline-first) com as regras de negócio já validadas em uso.

**Objetivo deste repositório:** reconstruir a aplicação como **sistema web moderno**, preservando integralmente as regras de negócio existentes e evoluindo UX, segurança, escalabilidade e manutenção.

**Estado em 2026-12-04:** fase de planejamento e fundação. O app Android original é a referência funcional; `brocados-lanches` é a referência primária de arquitetura, documentação e agentes; `restaurante-canto-verde` é referência complementar de interface, fluxos operacionais e funcionalidades administrativas.

### 1.1 Princípio de migração

- **Não reimplementar por intuição.** Toda funcionalidade deve ser rastreada ao comportamento do app Android (ver `docs/01-mapeamento-funcional.md`).
- **Preservar regra de negócio antes de melhorar UX.** Melhorias são bem-vindas quando não alteram o resultado de negócio.
- **Migração incremental por módulo.** Cada módulo nasce com domínio, API, tela, teste e documentação.

---

## 2. Como um agente deve trabalhar

1. Leia este arquivo e o documento da área que vai mexer antes de editar (`docs/04-arquitetura.md`, `docs/05-modelo-de-dados.md`, `docs/06-contrato-api.md`, etc.).
2. Verifique o estado atual (`git status`, arquivos existentes). Não sobrescreva trabalho em andamento.
3. Faça a menor mudança que resolve o problema. Não misture refatoração com funcionalidade.
4. Não invente dados de negócio (status, categorias, fluxos de caixa, regras de OS). Use o mapeamento em `docs/01-mapeamento-funcional.md`.
5. **Nenhum arquivo de código nasce sem teste.** Endpoint, componente, store, migração ou correção de bug exige teste automatizado correspondente.
6. Rode formatação, lint, typecheck, testes e validação de documentação antes de concluir. Se algo não puder ser executado, diga explicitamente o que ficou sem verificação.
7. Atualize a documentação quando a decisão ou o contrato mudar.
8. Peça confirmação antes de adicionar dependência estrutural, trocar a stack ou alterar o design system.
9. Responda e documente em **português**. Código, nomes de API, campos JSON e identificadores em **inglês**.

### 2.1 Fluxo de trabalho por tarefa

1. **Entender** — ler docs + código do módulo + mapeamento da funcionalidade original.
2. **Planejar** — identificar impacto (domínio, API, UI, dados, testes, docs).
3. **Implementar** — backend (domain → repository → service → handler) e/ou frontend (types → service → store → view/component).
4. **Validar** — testes automatizados + lint + typecheck + smoke manual quando aplicável.
5. **Documentar** — atualizar contrato/ADR/backlog/mapeamento conforme o caso.

### 2.2 Definição de pronto (DoD)

- [ ] Regra de negócio alinhada ao mapeamento do app original (ou desvio documentado).
- [ ] Validação no servidor (nunca confiar só no cliente).
- [ ] Testes automatizados cobrindo caminho feliz e casos de erro.
- [ ] Sem `float` para dinheiro; valores monetários em centavos (`int64`).
- [ ] Sem PII desnecessária em logs.
- [ ] Documentação atualizada (API/modelo/decisão quando aplicável).
- [ ] `make lint` e `make test` passando.

---

## 3. Regras de negócio inegociáveis

Estas regras foram extraídas do app Android atual e devem ser preservadas na migração (detalhes em `docs/01-mapeamento-funcional.md`).

1. **O servidor é a única fonte de verdade** para cálculos, totais, status, saldo de caixa e estoque. O cliente não calcula regra de negócio autoritativa.
2. **Ordem de Serviço (OS)** possui status: `aberto`, `em_andamento`, `aguardando_peca`, `pronto`, `entregue`, `cancelado`.
3. **Transição para `entregue`**: registra `data_fechamento`, acerta o saldo da OS (soma dos itens menos o que já foi pago) com pagamentos no caixa aberto (categoria "Venda de Serviço") e/ou parcelas a receber, e dá baixa de estoque dos itens do tipo produto (com registro em `movimentos_estoque`). Tudo deve ser atômico/transacional.
4. **Transição para `cancelado`**: registra `data_fechamento`. Sinal já pago fica no caixa até ser devolvido. Não gera movimento financeiro nem baixa de estoque.
5. **OS sem itens entregue**: não cria movimento financeiro; baixa de estoque só ocorre para itens produto existentes.
6. **Exclusão de OS**: remove itens vinculados e a OS. (Evolução web: avaliar soft-delete/auditoria; não perder rastreabilidade financeira.)
7. **Caixa**: apenas um caixa aberto por vez; abertura exige saldo inicial; fechamento calcula saldo final = saldo inicial + entradas - saídas e registra `data_fechamento`.
8. **Movimentos financeiros** pertencem a um caixa. Tipos: `entrada` e `saida`. Formas de pagamento: `dinheiro`, `credito`, `debito`, `pix`, `boleto`.
9. **Excluir caixa** remove também seus movimentos (comportamento atual). Evolução web deve exigir confirmação forte e auditoria.
10. **Estoque**: produto tem `estoque_atual`, `estoque_minimo`, `preco_custo`, `preco_venda`. Baixa ocorre na entrega de OS; alerta de estoque baixo quando `estoque_atual <= estoque_minimo` e `estoque_minimo > 0`.
11. **Cliente** é obrigatório na OS. Veículo é opcional, mas quando informado deve pertencer ao contexto do cliente.
12. **Itens da OS** são do tipo `produto` ou `servico`, com quantidade e valor unitário; o total da OS é a soma (`quantidade * valor_unitario`).
13. **Dinheiro é inteiro em centavos** (`int64`). Proibido `float`/`float64` para valores monetários no backend e no contrato. O frontend formata para exibição.
14. **Fuso da operação:** `America/Fortaleza`. Persistência em UTC; exibição no fuso local.
15. **Auditoria**: mutações administrativas/operacionais relevantes registram trilha (quem, quando, o quê, antes/depois) sem PII sensível desnecessária.
16. **Autenticação e autorização**: o app Android era sem login (local). A versão web **deve** ter autenticação (sessão/cookie HttpOnly) e perfis (`platform_admin`, `owner`, `operator`) para proteger dados e operações.
17. **Dados pessoais são minimizados**. Nome, telefone, CPF/CNPJ, endereço e placa existem para operação da oficina; não vão para logs nem mensagens de erro.

18. **Multiempresa:** todo dado operacional pertence a uma empresa e só é visível a ela. Coleção nova usa `scoped` no repositório (nunca `global`), e o teste de isolamento é atualizado. As regras 1 a 17 valem por empresa (ex.: um caixa aberto por empresa). O `platform_admin` cadastra empresas e só entra nos dados delas pelo acesso de suporte, auditado (`docs/adr/0009-acesso-do-administrador.md`). Ver `docs/adr/0003-multiempresa.md`.

19. **Orçamento:** OS do tipo `orcamento` fica em `aberto` até a resposta do cliente. Aprovar (tudo ou por item) a transforma em `servico`, com o mesmo número; recusar a encerra como `cancelado`. Sem aprovação não há execução, caixa nem estoque. Ver `docs/adr/0004-orcamento-com-aprovacao.md`.

20. **Contas a receber:** o valor pago de uma OS ou parcela é sempre a soma dos movimentos de caixa ligados a ela, nunca um campo gravado. Pagamentos e parcelas não passam do valor da OS. Ver `docs/adr/0005-contas-a-receber.md`.

21. **Módulo opcional** novo entra na lista de funcionalidades (ADR 0013): o servidor recusa o que está desligado, e desligar não apaga dados nem prende dinheiro.

---

## 4. Stack decidida

| Camada | Decisão | Observações |
|---|---|---|
| Backend | Go + Chi (`github.com/go-chi/chi/v5`) | Versão fixada em `backend/go.mod` |
| Banco | MongoDB 8+ | Driver oficial `go.mongodb.org/mongo-driver/v2` |
| Frontend | Vue 3 + Vite + TypeScript | Composition API, `<script setup lang="ts">` |
| Estado | Pinia | Stores no formato setup |
| Rotas | Vue Router | Views com lazy loading |
| Estilo | Tailwind CSS compilado | Tokens em `design-system/tokens.css`; sem CDN |
| Validação | Zod no frontend; validação explícita no backend | Servidor autoritativo |
| Testes backend | `testing` + `httptest` + testcontainers | Sem mock de MongoDB nos testes de repositório |
| Testes frontend | Vitest + Vue Test Utils + Playwright | Fluxo crítico ponta a ponta |
| Pacotes frontend | pnpm | Lockfile commitado |
| Auth admin | Sessão em cookie `HttpOnly` | Token opaco com hash no MongoDB |
| Logs | `log/slog` em JSON | Sem PII |
| Ambiente integrado | Docker Compose | MongoDB, API e web com health checks |

**Não troque** framework, banco, gerenciador de pacotes ou biblioteca de estado sem decisão explícita registrada em ADR.

---

## 5. Estrutura do repositório

Monorepo. Backend e frontend têm builds independentes; em produção, uma imagem única serve os dois
(`docs/adr/0006-conteiner-unico.md`).

```text
oficina-mecanica-web/
├── AGENTS.md
├── README.md
├── Makefile
├── compose.yaml
├── Dockerfile                # imagem única de produção
├── render.yaml
├── deploy/                   # nginx e inicialização da imagem única
├── .env.example
├── backend/
│   ├── cmd/api/              # composição, configuração e shutdown
│   ├── internal/
│   │   ├── config/           # env, timeouts, validação de configuração
│   │   ├── httpapi/          # router, handlers, middleware, respostas
│   │   ├── domain/           # entidades, enums, erros de negócio
│   │   ├── service/          # regras de negócio e casos de uso
│   │   ├── repository/       # MongoDB
│   │   └── platform/         # clock, IDs, log, senha, token
│   ├── scripts/seed/         # seed de desenvolvimento
│   ├── Dockerfile
│   ├── go.mod
│   └── go.sum
├── frontend/
│   ├── src/
│   │   ├── main.ts
│   │   ├── App.vue
│   │   ├── router/
│   │   ├── stores/
│   │   ├── services/         # cliente HTTP e endpoints tipados
│   │   ├── components/       # componentes reutilizáveis
│   │   ├── views/            # páginas
│   │   ├── features/         # regras de UI por domínio
│   │   ├── composables/
│   │   ├── types/
│   │   ├── utils/
│   │   └── styles/
│   ├── e2e/
│   ├── Dockerfile
│   ├── package.json
│   ├── pnpm-lock.yaml
│   ├── vite.config.ts
│   └── tsconfig.json
├── design-system/            # tokens e referência visual
├── docs/                     # documentação técnica e funcional
├── scripts/                  # validações do projeto
└── .github/workflows/        # CI
```

**Nomes:** pastas em `kebab-case`; componentes Vue em `PascalCase.vue`; stores `useXStore.ts`; composables `useX.ts`; arquivos Go em `snake_case.go`; pacotes Go curtos e minúsculos.

---

## 6. Comandos

O `Makefile` é o contrato de entrada. Se um alvo não existir, crie-o junto com a funcionalidade.

| Comando | Efeito |
|---|---|
| `make setup` | Instala dependências de backend e frontend |
| `make dev` | Sobe API e frontend em modo desenvolvimento |
| `make dev-api` | Só a API |
| `make dev-web` | Só o frontend |
| `make test` | Todos os testes (backend + frontend) |
| `make test-api` | `go test -race ./...` |
| `make test-web` | Vitest |
| `make test-e2e` | Playwright |
| `make test-image` | Compila e testa a imagem única de produção |
| `make lint` | Lint backend + frontend |
| `make fmt` | Formata Go e frontend |
| `make build` | Build de produção |
| `make up` | Sobe MongoDB, API e web via Compose |
| `make down` | Derruba containers |
| `make logs` | Logs do Compose |
| `make seed` | Aplica seed de desenvolvimento |

Nunca rode seed/teste contra banco de produção. Use `oficina_mecanica_dev` ou `oficina_mecanica_test`.

---

## 7. Backend — convenções

### 7.1 Camadas

```text
handler → service → repository → MongoDB
             ↓
           domain
```

- `cmd/api`: composição, config, shutdown. Sem regra de negócio.
- `httpapi`: parse/validação de entrada, chamada de service, mapeamento de erro para HTTP.
- `service`: regras de negócio e transações. Não importa `chi`/`net/http`/driver Mongo.
- `repository`: persistência e índices. Traduz erro do Mongo para erro de domínio.
- `domain`: entidades, enums, erros sentinela, regras puras.
- `platform`: clock, senha, token, log, IDs.

### 7.2 HTTP

- Rotas versionadas em `/api/v1`.
- Health checks: `/healthz` e `/readyz`.
- JSON como padrão; limite de corpo; timeout no servidor.
- Erros em formato consistente (`code`, `message`, `details` quando necessário).
- Sem PII em logs.
- Autenticação admin por sessão em cookie `HttpOnly` + proteção CSRF.

### 7.3 Domínio (módulos)

- `client` (clientes)
- `vehicle` (veículos)
- `product` (produtos/peças/estoque)
- `service_catalog` (serviços)
- `work_order` (ordens de serviço e itens)
- `cash` (caixa e movimentos financeiros)
- `dashboard` (indicadores)
- `user`/`auth` (usuários e sessão)
- `audit` (auditoria)

---

## 8. Frontend — convenções

- Vue 3 + Composition API + `<script setup lang="ts">`.
- Estado em Pinia (setup stores). Componentes não chamam API diretamente: `view/component -> store/composable -> service`.
- Formulários com validação (Zod) e feedback claro de erro.
- Tabelas/listas com estados de loading, vazio e erro.
- Valores monetários exibidos em BRL; entrada aceita formato brasileiro.
- Layout responsivo (desktop e mobile).
- Acessibilidade mínima: labels, foco visível, contraste, navegação por teclado.

### 8.1 Áreas

- **Painel (autenticado):** dashboard, clientes, veículos, produtos/estoque, serviços, ordens de serviço, caixa, configurações/usuários.
- **Futuro (opcional):** acompanhamento público de OS por código (fora do MVP de migração).

---

## 9. Qualidade e segurança

- Testes unitários para domínio/serviços/utilitários.
- Testes de integração para repositórios (Mongo real via testcontainers) e handlers (`httptest`).
- E2E para fluxos críticos: login, criar cliente/veículo, abrir OS, adicionar itens, entregar OS (gera caixa/estoque), abrir/fechar caixa.
- Sem segredo no repositório.
- Dependências auditadas periodicamente.
- Headers de segurança no proxy/API.
- Rate limit em login e endpoints sensíveis.

---

## 10. Documentação obrigatória

Manter atualizados:

- `docs/01-mapeamento-funcional.md` — mapeamento do app Android -> web.
- `docs/02-plano-migracao.md` — fases e estratégia de migração.
- `docs/03-prd.md` — requisitos.
- `docs/04-arquitetura.md` — arquitetura.
- `docs/05-modelo-de-dados.md` — modelo de dados.
- `docs/06-contrato-api.md` — contrato REST.
- `docs/08-backlog.md` — backlog e status.
- `docs/adr/` — decisões arquiteturais.

---

## 11. Referências

- **Primária (arquitetura/docs/agentes):** `../brocados-lanches/`
- **Complementar (interface/fluxos/admin):** `../restaurante-canto-verde/`
- **Fonte funcional (regras de negócio):** `../oficina-mecanica/` (app Android)
