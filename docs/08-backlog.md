# Backlog

## Concluído

- Regras críticas de OS, caixa e estoque com testes de integração.
- Telas com paridade ao app, barra de navegação e listas em blocos no celular, e modo escuro.
- Autenticação, troca da própria senha, perfis, CSRF, limite de login e auditoria.
- Várias empresas com dados isolados e migração do banco anterior.
- Estoque só por movimentação, custo da peça na OS, conferência da gaveta e resultado sem aportes e
  retiradas.
- Orçamento com validade, aprovação total ou por item e conversão em OS.
- Contas a receber: sinal, pagamento dividido, parcelas, fiado e taxa de cartão.
- Listagens paginadas, log por requisição e tempo limite no frontend.
- Grupos de produtos e código interno; busca de peças e serviços na OS por nome ou código.
- Impressão da OS com a logo da empresa e destaque para itens e valores.
- Orçamento e aviso de veículo pronto por WhatsApp, pelo link com texto pronto
  ([ADR 0010](adr/0010-mensagens-por-whatsapp.md)).
- Vistoria de entrada na OS com checklist, fotos e linha de assinatura na impressão
  ([ADR 0011](adr/0011-vistoria-de-entrada.md)).
- Aprovação online do orçamento pelo cliente, total ou por item, por link
  ([ADR 0012](adr/0012-aprovacao-online.md)).
- Ajuda em cada tela: botão "?" junto ao que precisa de explicação e "Como usar esta tela".
- Build, lint, testes unitários, ponta a ponta, Docker Compose e CI.

## Pendente

- Backup automático e primeiro teste de restauração em produção ([guia](12-backup-e-restauracao.md)).
- Busca nas opções de cliente e veículo da OS, em vez de carregar todas.
- Limite de login compartilhado, caso haja mais de uma instância da API.
- Validação de CPF/CNPJ, aviso de placa repetida e transferência de veículo entre clientes.
- Limites para o `operator` alterar preços e cancelar OS.
- Envio automático por WhatsApp: contratar, cadastrar os modelos e receber a confirmação de entrega por webhook
  ([ADR 0010](adr/0010-mensagens-por-whatsapp.md)).
- Avisar a oficina quando o cliente responde ao orçamento pelo link.
- Autocadastro, cobrança e exportação de dados por empresa.

## Proposto (exige aprovação antes de implementar)

Os itens com * mudam regras do `AGENTS.md`.

Gestão:

1. Contas a pagar com vencimento e recorrência.
2. Mecânico responsável, produtividade e comissão.
3. Histórico do veículo e do cliente; quilometragem da OS atualiza o veículo.
4. Fornecedores e compras; aviso de falta de peça na OS; tela do histórico de estoque.
5. Relatórios de lucro e de peças e serviços mais vendidos, com exportação em CSV.
- Baixa de parcela perdida, juros e multa por atraso; taxa de crédito por número de parcelas.

Atendimento:

- Queixa, diagnóstico, previsão de entrega e desconto na OS.
- Vistoria: assinatura na tela, conferência na saída, itens por empresa e fotos fora do banco.
- Garantia e estorno de OS entregue.*
- Agenda, lembretes de revisão e quadro de OS por status.
- Nota fiscal (NFS-e/NF-e), hoje fora do escopo no PRD.

## Fora do escopo

- Importação dos dados do app Android.
