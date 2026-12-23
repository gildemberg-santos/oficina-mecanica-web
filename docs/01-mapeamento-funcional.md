# Mapeamento funcional (Android → Web)

Fonte: repositório `oficina-mecanica` (React Native + SQLite).

## Telas e operações

| App | Web | API |
|---|---|---|
| Dashboard com cartões configuráveis | `/dashboard` | `GET /dashboard/summary` |
| Clientes: busca por nome, telefone, CPF/CNPJ; filtro "com OS" | `/clients` | `/clients` |
| Veículos: busca por placa, modelo, marca; "na oficina" | `/vehicles` | `/vehicles` |
| Peças: busca, estoque baixo | `/products` | `/products` |
| Serviços | `/services` | `/services` |
| OS: lista, filtros, formulário, detalhe, impressão | `/work-orders` | `/work-orders` |
| Caixa atual, histórico, movimentos, "OS Finalizadas" | `/cash` | `/cash-registers`, `/cash-movements` |
| Configurações: modo escuro | `/settings` | — |

## Regras preservadas

- Status: `aberto` → `em_andamento` ⇄ `aguardando_peca` → `pronto` → `entregue`. `cancelado` a partir de qualquer status não final.
- Entrega: data de fechamento, entrada no caixa aberto ("Venda de Serviço", soma dos itens, descrição `OS #n - cliente`) e baixa de estoque das peças ainda cadastradas. Estoque pode ficar negativo.
- Cancelamento: só data de fechamento.
- OS exige cliente e ao menos um item. Item repetido soma quantidade. O preço vem do cadastro.
- Veículo exige placa ou modelo. Peça exige descrição e preço de venda.
- Saldo do caixa = inicial + entradas − saídas. Um caixa aberto por vez.
- Categorias: Venda de Serviço, Venda de Peça, Pagamento OS, Despesa Operacional, Compra de Peças, Retirada, Aporte (só na web), Outros.
- Estoque baixo: `estoque <= mínimo` e `mínimo > 0`.

## Desvios em relação ao app

| App | Web | Motivo |
|---|---|---|
| Entrega sem caixa aberto, sem lançamento | Entrega bloqueada | Nenhuma venda fica fora do caixa |
| "OS Finalizadas" lista OS sem lançamento no caixa atual, podendo lançar duas vezes | Lista OS sem lançamento em nenhum caixa | Evitar cobrança em duplicidade |
| Entrega sempre em dinheiro | Forma de pagamento escolhida (padrão dinheiro) | Relatório correto |
| Preço do item fixo | Preço editável na OS | Descontos e ajustes |
| Exclusão definitiva de OS | Exclusão lógica, só `owner` | Rastreabilidade |
| Excluir cliente/veículo com OS | Bloqueado | Não deixar OS órfã |
| Editar/excluir movimento | Só em caixa aberto e só `owner` | Saldo fechado não muda |
| Datas calculadas em UTC | `America/Fortaleza` | Fuso da operação |
| "Abertas há +7 dias" abre a lista de abertas | Abre o filtro dos 7+ dias | Mostrar o que o cartão conta |
| Estoque editável no cadastro da peça | Definido na criação; depois só por movimentação | Editar a peça não desfaz baixa feita ao mesmo tempo |
| Orçamento com o mesmo ciclo da OS de serviço | Precisa de aprovação do cliente ([ADR 0004](adr/0004-orcamento-com-aprovacao.md)) | Não executar nem cobrar sem autorização |
| Item da OS sem custo | Custo da peça copiado no lançamento e atualizado na entrega | Permitir calcular o lucro |
| Fechamento sem conferência | Pede o dinheiro contado e registra a diferença; o saldo final não muda | Conferir a gaveta, que não inclui Pix, cartão e boleto |
| Toda entrada é faturamento e toda saída é despesa | Aporte e Retirada ficam fora do resultado | Dinheiro do dono não é receita nem despesa |
| Personalização do dashboard no aparelho | No navegador (`localStorage`) | Preferência de interface |
| Impressão por HTML próprio | Impressão do navegador na tela da OS | Mesmo conteúdo |

| Uma oficina por aparelho | Várias empresas isoladas; regras valem por empresa | Atender outras oficinas |
| Cabeçalho "Oficina Mecânica" na impressão | Nome e dados da empresa | Cada oficina imprime o seu |

A movimentação manual de estoque existia no store do app, sem tela; na web tem tela.

## Fora do escopo

Importação dos dados do app Android (decisão de 2026-12-22).
