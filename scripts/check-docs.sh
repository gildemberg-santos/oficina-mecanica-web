#!/usr/bin/env bash
# Confere os documentos obrigatórios e os links relativos.
set -euo pipefail
cd "$(dirname "$0")/.."
fail=0
for f in docs/README.md docs/01-mapeamento-funcional.md docs/02-plano-migracao.md docs/03-prd.md \
  docs/04-arquitetura.md docs/05-modelo-de-dados.md docs/06-contrato-api.md docs/08-backlog.md \
  docs/11-guia-desenvolvimento.md docs/12-backup-e-restauracao.md docs/adr; do
  [ -e "$f" ] || { echo "faltando: $f"; fail=1; }
done
while IFS= read -r file; do
  while IFS= read -r link; do
    target=${link%%#*}
    [ -z "$target" ] || [ -e "$(dirname "$file")/$target" ] || { echo "link quebrado em $file: $link"; fail=1; }
  done < <(grep -oE '\]\([^)]+\)' "$file" | sed -E 's/^\]\((.*)\)$/\1/' | grep -vE '^(https?:|mailto:)' || true)
done < <(find README.md docs -name '*.md' 2>/dev/null)
[ "$fail" = 0 ] && echo "docs ok"
exit "$fail"
