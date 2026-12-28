# ADR 0010 — Mensagens ao cliente por WhatsApp

**Data:** 2026-12-28 · **Status:** proposto

## Contexto

A oficina quer mandar o orçamento e o aviso de veículo pronto pelo WhatsApp. O envio pelo servidor exige um provedor,
custo por mensagem e modelos aprovados; o link `wa.me` com texto pronto não exige nada.

## Decisão

- **Link é o padrão.** O servidor monta o texto e o endereço; a tela mostra a prévia e abre o WhatsApp de quem atende,
  que confere e envia do número da própria oficina.
- **Envio automático fica pronto e desligado.** O serviço depende da interface `Messenger`; o adaptador é o da API
  oficial da Meta (WhatsApp Cloud API). Ele só liga com `WHATSAPP_COMPANY_ID`, `WHATSAPP_PHONE_NUMBER_ID` e
  `WHATSAPP_ACCESS_TOKEN`, e só para essa empresa, porque o número não pode falar em nome das outras.
- "Automático" quer dizer sem abrir o WhatsApp. Continua sendo uma pessoa que clica em enviar; mudar o status da OS não
  dispara mensagem.
- O orçamento só é enviado enquanto pendente e dentro da validade; o aviso, só com a OS em `pronto`.
- A OS guarda em `messages` só o último envio de cada tipo, com a versão (`updatedAt`) descrita. Registrar o envio **não**
  muda `updatedAt`, para não invalidar a aprovação ([ADR 0004](0004-orcamento-com-aprovacao.md)). Se o orçamento mudar
  depois, a tela pede novo envio.
- Pelo link, o status é `aberta`: não há como saber se a mensagem saiu. No automático, é `aceita` pelo provedor, o que
  não confirma a entrega.
- O envio automático é reservado no banco antes da chamada; repetir exige falha ou um minuto de espera.
- Auditoria e logs não levam número nem texto.

## Modelos a cadastrar na Meta

Categoria *utility*, idioma `pt_BR`, campos posicionais. Os textos precisam ser iguais aos de `autoTexts`
(`backend/internal/service/message.go`), usados na prévia.

`oficina_orcamento`:

> Olá, {{1}}! Aqui é da {{2}}. Seu orçamento nº {{3}}, {{4}}, ficou em {{5}} e vale até {{6}}. Itens: {{7}}. Para
> aprovar ou tirar dúvidas, fale com a oficina pelo telefone {{8}}. Obrigado!

`oficina_veiculo_pronto`:

> Olá, {{1}}! Aqui é da {{2}}. O serviço da OS nº {{3}}, {{4}}, está pronto e o veículo já pode ser retirado. Saldo
> a pagar: {{5}}. Em caso de dúvida, fale com a oficina pelo telefone {{6}}. Obrigado!

## Alternativas descartadas

- **Z-API e outras não oficiais:** preço fixo e uso do número atual, mas fora da plataforma da Meta, com risco de
  bloqueio do número da oficina.
- **Twilio:** mesma API oficial com uma tarifa a mais por mensagem.
- **Credenciais por empresa no banco:** exigiria guardar segredos cifrados; fica para quando mais de uma oficina contratar.

## Consequências

- Respostas ao número do envio automático não aparecem no sistema; por isso o modelo informa o telefone da oficina.
- Sem webhook, a falha que a Meta descobre depois de aceitar não aparece na OS.
- Antes de ligar, a oficina precisa da autorização do cliente para receber mensagens.
