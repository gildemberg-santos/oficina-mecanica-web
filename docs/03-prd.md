# Requisitos

## Objetivo

Levar para a web a gestão da oficina hoje feita no app Android, com login e uso em vários aparelhos.

## Perfis

| Operação | platform_admin | owner | operator |
|---|---|---|---|
| Cadastrar, desativar empresas e redefinir senha de owner | ✔ | — | — |
| Ligar e desligar módulos opcionais | ✔ | — | — |
| Acessar a empresa como owner para dar suporte (auditado) | ✔ | — | — |
| Alterar a própria senha | ✔ | ✔ | ✔ |
| Cadastros, OS, abrir/fechar caixa, lançar movimento | — | ✔ | ✔ |
| Excluir OS, excluir caixa, editar/excluir movimento | — | ✔ | — |
| Usuários, taxas de cartão e auditoria da empresa | — | ✔ | — |

## Requisitos

- Regras do [mapeamento funcional](01-mapeamento-funcional.md), calculadas no servidor.
- Dinheiro em centavos inteiros.
- Peças com código interno gerado por grupo e subgrupo; busca por nome ou código na OS.
- Entrega de OS atômica e aplicada uma única vez.
- Orçamento com validade e aprovação total ou por item, convertido em OS.
- Aprovação online pelo cliente, total ou por item, por link sem login que expira com a validade.
- Contas a receber: sinal, pagamento dividido, parcelas, fiado e taxa de cartão.
- Orçamento e aviso de veículo pronto por WhatsApp, com texto pronto e registro do último envio.
- Vistoria de entrada na OS, com checklist e até 12 fotos.
- Uso em desktop e celular, em português, com modo escuro.
- Auditoria das mutações sem dados pessoais.
- Módulos opcionais ligados e desligados pelo administrador, no geral e por empresa ([ADR 0013](adr/0013-funcionalidades-por-empresa.md)).
- Várias empresas, sem acesso aos dados umas das outras. Cada login pertence a uma só.

## Fora do escopo

Importação dos dados do app; autocadastro de empresas; cobrança por empresa; acompanhamento público de OS (o link do cliente mostra só o orçamento pendente); emissão fiscal.
