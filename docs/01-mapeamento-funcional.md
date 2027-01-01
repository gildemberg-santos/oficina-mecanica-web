# Mapeamento funcional (Android → Web)

Fonte: repositório `oficina-mecanica` (React Native + SQLite).

## Telas e operações

| App | Web | API |
|---|---|---|
| Dashboard com cartões configuráveis | `/dashboard` | `GET /dashboard/summary`, `GET /dashboard/charts` (dono) |
| Clientes: busca por nome, telefone, CPF/CNPJ; filtro "com OS" | `/clients` | `/clients` |
| Veículos: busca por placa, modelo, marca; "na oficina" | `/vehicles` | `/vehicles` |
| Peças: busca, estoque baixo | `/products` | `/products` |
| — (só na web) | `/product-groups` | `/product-groups` |
| Serviços | `/services` | `/services` |
| OS: lista, filtros, formulário, detalhe, impressão | `/work-orders` | `/work-orders` |
| Caixa atual, histórico, movimentos, "OS Finalizadas" | `/cash` | `/cash-registers`, `/cash-movements` |
| — (só na web) | `/receivables` | `/receivables` |
| Configurações: modo escuro | `/settings` | — |

## Regras preservadas

- Status: `aberto` → `em_andamento` ⇄ `aguardando_peca` → `pronto` → `entregue`. `cancelado` a partir de qualquer status não final.
- Entrega: data de fechamento, acerto do saldo no caixa aberto ("Venda de Serviço", descrição `OS #n - cliente`) e baixa de estoque das peças ainda cadastradas. Estoque pode ficar negativo.
- Cancelamento: só data de fechamento.
- OS exige cliente e ao menos um item. Item repetido soma quantidade. O preço vem do cadastro.
- Veículo exige placa ou modelo. Peça exige descrição e preço de venda.
- Saldo do caixa = inicial + entradas − saídas. Um caixa aberto por vez.
- Categorias: Venda de Serviço, Venda de Peça, Pagamento OS, Despesa Operacional, Compra de Peças, Retirada, Outros. Só na web: Aporte, Taxa de Cartão, Devolução.
- Estoque baixo: `estoque <= mínimo` e `mínimo > 0`.

## Desvios em relação ao app

| App | Web | Motivo |
|---|---|---|
| Entrega sem caixa aberto, sem lançamento | Entrega bloqueada, salvo se todo o saldo ficar a prazo | Nenhuma venda fica fora do caixa |
| "OS Finalizadas" lista OS sem lançamento no caixa atual, podendo lançar duas vezes | Lista OS com valor que não foi pago nem parcelado, e lança só esse valor | Evitar cobrança em duplicidade |
| Entrega sempre em dinheiro e pelo total | Sinal, várias formas de pagamento, parcelas e fiado ([ADR 0005](adr/0005-contas-a-receber.md)) | Como a oficina recebe de fato |
| Preço do item fixo | Preço editável na OS | Descontos e ajustes |
| Exclusão definitiva de OS | Exclusão lógica, só `owner` | Rastreabilidade |
| Excluir cliente/veículo com OS | Bloqueado | Não deixar OS órfã |
| Editar/excluir movimento | Só em caixa aberto e só `owner`; pagamento de OS só pode ser excluído | Saldo fechado não muda |
| Datas calculadas em UTC | `America/Fortaleza` | Fuso da operação |
| "Abertas há +7 dias" abre a lista de abertas | Abre o filtro dos 7+ dias | Mostrar o que o cartão conta |
| Estoque editável no cadastro da peça | Definido na criação; depois só por movimentação | Editar a peça não desfaz baixa feita ao mesmo tempo |
| Orçamento com o mesmo ciclo da OS de serviço | Precisa de aprovação do cliente ([ADR 0004](adr/0004-orcamento-com-aprovacao.md)) | Não executar nem cobrar sem autorização |
| Código da peça livre | Também código interno único, gerado pelo grupo ([ADR 0007](adr/0007-codigo-interno-e-grupos.md)); grupo obrigatório | Identificar e achar a peça sem ambiguidade |
| Peça e serviço escolhidos em listas na OS | Busca única por nome ou código | Inclusão mais rápida |
| Item da OS sem custo | Custo da peça copiado no lançamento e atualizado na entrega | Permitir calcular o lucro |
| Fechamento sem conferência | Pede o dinheiro contado e registra a diferença; o saldo final não muda | Conferir a gaveta, que não inclui Pix, cartão e boleto |
| Toda entrada é faturamento e toda saída é despesa | Aporte e Retirada ficam fora do resultado | Dinheiro do dono não é receita nem despesa |
| "Canceladas" soma todo o histórico | "Canceladas no mês", pela data de fechamento; a lista de canceladas filtra o período pelo fechamento | Número que acompanha o mês, em vez de só crescer |
| Personalização do dashboard no aparelho | No navegador (`localStorage`) | Preferência de interface |
| Dashboard só com números | Gráficos de OS no pátio (dono e operador) e a receber por vencimento (só o dono), no lugar dos cartões equivalentes | Comparar de relance |
| Dashboard sem evolução no tempo | Faturamento e despesas dos últimos 6 meses, variação sobre o mês anterior, resultado no mês e divisão entre peças e serviços (só o dono) | Acompanhar o resultado |
| Todos os cartões visíveis, por área | Primeiro o que pede ação, depois os números principais e por fim os gráficos; canceladas e totais de cadastro escondidos por padrão | Destacar o que importa hoje |
| Sem mensagem ao cliente | Orçamento e aviso de veículo pronto por WhatsApp ([ADR 0010](adr/0010-mensagens-por-whatsapp.md)) | Avisar sem digitar |
| — | O cliente responde ao orçamento por link, sem login ([ADR 0012](adr/0012-aprovacao-online.md)) | Autorização dada por ele mesmo |
| Impressão por HTML próprio | Impressão do navegador na tela da OS | Mesmo conteúdo |

| Sem registro do estado do veículo | Vistoria de entrada com checklist e fotos ([ADR 0011](adr/0011-vistoria-de-entrada.md)) | Provar o que já existia na chegada |
| Uma oficina por aparelho | Várias empresas isoladas; regras valem por empresa | Atender outras oficinas |
| Cabeçalho "Oficina Mecânica" na impressão | Logo, nome e dados da empresa | Cada oficina imprime o seu |

A movimentação manual de estoque existia no store do app, sem tela; na web tem tela.

## Fora do escopo

Importação dos dados do app Android (decisão de 2026-12-22).
