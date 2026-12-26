# ADR 0009 — O administrador acessa a empresa para dar suporte

**Data:** 2026-12-26 · **Status:** aceito · **Muda:** [ADR 0003](0003-multiempresa.md)

## Contexto

O `platform_admin` não via os dados das empresas. Para ajudar um dono, precisava pedir a senha dele ou redefini-la, o que
tira o acesso do próprio dono.

## Decisão

- Em **Empresas**, o administrador escolhe **Acessar** e entra na empresa com as permissões de `owner`
  (`POST /companies/{id}/access`). Só empresas ativas.
- A entrada troca a sessão de administrador por uma sessão própria, marcada com `actingCompanyId`, de no máximo 2 horas.
  `POST /auth/leave-company` encerra essa sessão e devolve uma de administrador.
- A conta vem com `impersonating: true`, e a tela mostra no topo em qual empresa ele está, com **Voltar para Empresas**.
- Entrar, sair e o que ele altera vão para a auditoria da empresa, marcados com `byAdmin`.
- Ele não troca a senha de ninguém da equipe, e não alcança as rotas da plataforma
  enquanto está dentro da empresa.
- Desativar a empresa derruba também o acesso do administrador.

## Consequências

- O isolamento entre empresas continua: a sessão dentro de uma empresa só enxerga aquela empresa.
- O que ele registra (um caixa aberto ou uma OS, por exemplo) fica com o id dele, que não está na lista de usuários da empresa.
