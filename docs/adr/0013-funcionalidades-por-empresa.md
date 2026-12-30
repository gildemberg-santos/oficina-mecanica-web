# ADR 0013 — Funcionalidades ligadas e desligadas pelo administrador

**Data:** 2026-12-30 · **Status:** proposto

## Contexto

O responsável quer escolher quais módulos opcionais cada empresa usa, para liberar aos poucos e atender perfis diferentes,
sem publicar outra versão.

## Decisão

- **Dois níveis**, só do `platform_admin`: a chave geral de cada funcionalidade e a exceção por empresa. A exceção vale mais;
  sem ela, vale a geral; sem nenhuma, **ligada**. Publicar esta versão não muda nada para ninguém.
- **Só módulos opcionais.** O essencial não tem chave. A lista fica no código (`domain/feature.go`); chave desconhecida é
  recusada.
- **O servidor recusa** com 403 `FEATURE_DISABLED`; a tela só esconde. `features`, na conta, diz à tela o que mostrar.
- **Desligar não apaga nada e não prende ninguém.** Configuração e histórico ficam e voltam ao religar. O que envolve dinheiro
  já em andamento vai até o fim.
- **Não substitui a escolha do dono.** O módulo que ele liga em Configurações continua dependendo dele.
- **Guardado no MongoDB:** a geral em `settings` (`feature_<chave>`) e a exceção em `companies.features`. Sem serviço externo nem
  dependência nova.
- **Registro:** a mudança na empresa vai para a auditoria dela; a geral, que não é de empresa nenhuma, vai para o log.

| Chave | Desligada |
|---|---|
| `approval_link` | não gera link, e os já enviados param de abrir; voltam se for religada antes de vencerem |
| `inspection` | não registra nem altera; a vistoria já feita continua visível na OS |
| `whatsapp` | some o botão de mensagem da OS e o servidor recusa a prévia e o envio |
| `receivables` | a entrega exige receber tudo; parcela já criada ainda é recebida e remarcada, pela OS |

## Alternativas

- **Variável de ambiente:** exige reiniciar e não separa empresas.
- **Serviço de feature flags:** liberação por porcentagem e testes A/B, de que não precisamos, com custo e mais uma dependência.

## Consequências

- A chave geral fica em memória por 30 segundos: com mais de uma instância, a mudança leva até esse tempo nas outras.
- A tela aberta só atualiza o menu ao recarregar; até lá, o servidor recusa.
- Com Contas a receber desligada, o menu some, mas a tela continua acessível pela OS com parcela em aberto.
