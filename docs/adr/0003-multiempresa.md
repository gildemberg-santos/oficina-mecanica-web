# ADR 0003 — Várias empresas em um banco compartilhado

**Data:** 2026-12-22 · **Status:** aceito, alterado pelo [ADR 0009](0009-acesso-do-administrador.md)

## Contexto

O sistema passa a atender várias oficinas. Definido com o responsável: empresas são cadastradas
só pelo administrador da plataforma (sem autocadastro) e cada login pertence a uma empresa.

## Decisão

- Um banco só, com `companyId` em todos os documentos operacionais.
- O isolamento fica no repositório: coleções `scoped` filtram e gravam a empresa do usuário da
  sessão e recusam a operação sem ela. A API nunca recebe `companyId` do cliente.
- Perfil `platform_admin`, sem empresa, para cadastrar, desativar e redefinir senha do `owner`.

## Alternativa descartada

Um banco por empresa isola mais, mas multiplica índices, migrações, conexões e backups.

## Consequências

- E-mail é único em toda a plataforma: quem cria um usuário descobre se o e-mail já existe.
- O administrador pode redefinir a senha de um `owner` e, com ela, ver os dados da empresa. A
  redefinição fica na auditoria da empresa.
- Backup e restauração são do banco inteiro.
- Bancos anteriores são migrados ao subir a API: os dados vão para a empresa "Minha Oficina".
