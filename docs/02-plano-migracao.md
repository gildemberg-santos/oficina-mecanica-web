# Plano de migração

| Fase | Situação |
|---|---|
| 1. Fundação, build e CI | Concluída |
| 2. Regras críticas (OS, caixa, estoque, dinheiro) | Concluída |
| 3. Paridade de telas | Concluída |
| 4. Segurança, auditoria e documentação | Concluída |
| 5. Importação dos dados do app | Fora do escopo por decisão |
| 6. Várias empresas | Concluída |
| 7. Implantação em produção | Pendente |

Sem importação, cada oficina começa com a base vazia: cadastre clientes, veículos, peças (com o
estoque atual) e serviços, e abra o caixa com o saldo do dia. OS antigas continuam no app.

Antes de produção: HTTPS, `APP_ENV=production`, MongoDB com autenticação e backup, e remover as
variáveis `ADMIN_BOOTSTRAP_*` após o primeiro acesso.
