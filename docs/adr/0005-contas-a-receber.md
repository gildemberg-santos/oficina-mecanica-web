# ADR 0005 — Contas a receber

**Data:** 2026-12-23 · **Status:** aceito

## Contexto

A entrega lançava o total da OS de uma vez, em uma forma de pagamento. A oficina recebe sinal, divide
o pagamento, parcela e vende fiado. O responsável aprovou mudar a regra.

## Decisão

- Pagamento de OS é um movimento de caixa com `workOrderId`. O valor pago é sempre somado dos
  movimentos, nunca gravado: excluir um lançamento ou um caixa reabre a dívida sem passo extra.
- Na entrega, pagamentos e parcelas têm de somar o saldo. Sem detalhe, o saldo é recebido inteiro.
- Parcela é um documento de `receivables`; fiado é uma parcela só. Aceita recebimento parcial.
- Faturamento é por caixa: parcela só conta quando recebida. Devolução reduz o faturamento.
- Taxa de cartão é uma saída ligada ao pagamento, calculada no servidor com a taxa da empresa.
- Todo recebimento trava o caixa aberto e, no sinal, também grava na OS. Isso impede que operações
  simultâneas passem do saldo.

## Alternativa descartada

Gravar o valor pago na OS e na parcela agilizaria as listas, mas exigiria corrigi-lo em toda exclusão
de movimento ou de caixa, com risco de divergência.

## Consequências

- O índice único de `workOrderId` em `cash_movements` é removido ao subir a API. Uma versão anterior da
  API não deve voltar a rodar sobre o banco depois disso.
- Lançamento de OS não pode mais ser editado; exclui-se e registra-se de novo.
- OS antiga cujo lançamento foi editado para menos aparece em "OS finalizadas" com a diferença.
- Venda no cartão entra no caixa na hora, já descontada a taxa; o prazo da operadora não é controlado.
- Há uma taxa só para crédito, qualquer que seja o número de parcelas.
