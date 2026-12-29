# ADR 0011 — Vistoria de entrada com checklist e fotos

**Data:** 2026-12-29 · **Status:** proposto

## Contexto

O app não registra como o veículo chegou. Sem isso, a oficina não tem como mostrar que um risco já existia. O
responsável pediu checklist e fotos na OS, com limite de tamanho e quantidade, guardadas como o projeto já faz com a
logo.

## Decisão

- A vistoria é parte da OS (`work_orders.inspection`), uma por OS, inclusive em orçamentos. Os itens são fixos, cada um
  com `ok`, `avaria` ou `ausente` e observação. Item não conferido não é gravado nem aparece como "OK".
- As imagens ficam no MongoDB, em `inspection_images`, uma por documento e fora da OS, que é lida nas listagens.
- Até 12 fotos por OS, em JPEG, de até 500 KB e 1600 × 1600 pixels. O navegador reduz para 1280 pixels antes de enviar,
  o que também descarta os metadados do arquivo, como a localização.
- Foto e referência são gravadas na mesma transação. Envios simultâneos disputam o documento da OS e são repetidos, então
  o limite vale sempre.
- A vistoria não muda o `updatedAt` da OS, que é a versão do orçamento avaliada pelo cliente
  ([ADR 0004](0004-orcamento-com-aprovacao.md)). O checklist tem versão própria: quem abriu a tela antes de outra
  gravação recebe 409.
- `owner` e `operator` alteram a vistoria até a entrega ou o cancelamento. Cada mudança vai para a auditoria só com
  quantidades, sem textos.

## Alternativas descartadas

- **Armazenamento de objetos** (Cloudflare R2, Backblaze B2): mais barato por GB, mas exige contratar, guardar
  credenciais e manter um segundo backup. É o caminho quando as fotos pesarem no banco; só `inspection_images` muda.
- **Checklist configurável por empresa:** pede tela de cadastro e versão de modelo. Fica para quando houver demanda.

## Consequências

- Uma OS ocupa no máximo 6 MB em fotos. No Atlas M0 (512 MB), cerca de 80 OS com o limite cheio esgotam o banco, e sem
  espaço a oficina não grava mais nada. Acompanhe o uso no Atlas.
- O backup do banco inclui as fotos e cresce junto.
- As fotos não são apagadas sozinhas, nem com a exclusão da OS, que é lógica; só deixam de ser servidas.
- As fotos podem mostrar placa e objetos pessoais: exigem login e nunca vão para o cache do navegador nem para os logs.
- A impressão da OS leva o checklist e uma linha para o cliente assinar no papel, sem as fotos. Assinatura na tela segue
  no backlog.
