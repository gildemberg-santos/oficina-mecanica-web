# ADR 0012 — Aprovação do orçamento pelo cliente, por link

**Data:** 2026-12-30 · **Status:** proposto · **Complementa:** [ADR 0004](0004-orcamento-com-aprovacao.md)

## Contexto

A aprovação era registrada pela oficina, a partir do que o cliente dizia. O responsável pediu que o próprio cliente
aprove, tudo ou por item, sem criar login.

## Decisão

- A oficina gera um link para uma versão (`updatedAt`) do orçamento pendente. O cliente abre, escolhe os itens e aprova ou
  recusa. O resultado é o mesmo do ADR 0004; `decision.online` indica que veio do link, e `decision.by` fica vazio.
- **Token** de 256 bits, guardado só como hash. Por isso o endereço aparece apenas ao gerar; gerar de novo mantém válidos os
  5 links mais recentes da mesma versão, para não derrubar o que o cliente já recebeu.
- **Fora dos logs:** o token vai depois do `#` no endereço (`/orcamento#token`), que o navegador não envia ao servidor, e
  chega à API no cabeçalho `X-Budget-Token`.
- **Quando deixa de valer:** com a resposta, a edição do orçamento, o fim da validade, o cancelamento do link, a exclusão da
  OS ou a desativação da empresa. Orçamento antigo sem validade não pode ter link.
- **O cliente vê só o que precisa:** oficina, número, veículo, itens e valores. Custo, código, observações e dados do cadastro
  não saem da API. Respondido, vencido ou alterado, o link não mostra mais itens nem valores.
- **Multiempresa:** `OrderByApprovalToken` é a única leitura de OS sem empresa no contexto. O token identifica a empresa, como
  numa sessão, e o restante segue pelo repositório com a empresa definida.
- **Limites:** 60 acessos por link e 30 links inválidos por IP, a cada 5 minutos. O limite por IP nunca barra um link válido,
  porque atrás do proxy da hospedagem vários clientes podem chegar com o mesmo IP.
- Abrir o link não altera nada: robôs de prévia de mensagem não respondem pelo cliente.
- Gerar ou cancelar o link não muda a versão da OS e vai para a auditoria, sem o token.

## Alternativas descartadas

- **Assinatura eletrônica (ZapSign, Clicksign):** prova mais forte, mas com mensalidade, e assina o documento inteiro, sem
  escolha de itens. Pode ser somada depois para serviços caros.
- **Token legível no banco:** permitiria mostrar o link de novo, mas uma cópia do banco daria acesso aos orçamentos pendentes.
- **Código por SMS ou WhatsApp antes de aprovar:** exige provedor pago.

## Consequências

- Quem tiver o link pode responder: ele prova que a resposta veio por ali, não a identidade de quem respondeu.
- A oficina não recebe aviso da resposta; ela aparece ao abrir a OS.
- A mensagem do envio automático ([ADR 0010](0010-mensagens-por-whatsapp.md)) usa um modelo fixo e não leva o link. Copie-o
  na tela da OS.
