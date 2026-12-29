# Backup e restauração

O banco tem dados pessoais e financeiros de todas as empresas. Um backup só conta depois de
restaurado com sucesso ao menos uma vez.

As fotos das vistorias ficam no banco e são a parte que mais cresce: acompanhe o espaço usado no Atlas.

| Meta | Valor |
|---|---|
| Frequência | diária |
| Retenção | 30 dias |
| Teste de restauração | antes de usar com dados reais e a cada 3 meses |

## Backup do Atlas

Depende do plano; confira na aba **Backup** do cluster.

| Plano | O que oferece |
|---|---|
| M0 (gratuito) | nada por padrão; pode haver backup diário pago, em prévia, com as 4 últimas cópias |
| Flex | diário e automático, guardado por até 8 dias |
| M10 ou maior | agenda e retenção configuráveis; use diário com 30 dias |

M0 e Flex não cumprem a retenção de 30 dias: complete com a cópia manual abaixo. Passar de M0 ou
Flex para um plano dedicado apaga as cópias existentes; faça uma manual antes.

Fontes: [M0](https://www.mongodb.com/docs/atlas/backup/cloud-backup/free-cluster-backup/),
[Flex e demais planos](https://www.mongodb.com/docs/atlas/backup-restore-cluster/).

## Cópia manual

Precisa de Docker. No Atlas, crie um usuário só para isso, com a permissão `read` no banco
`oficina_mecanica`, e libere o seu IP em **Network Access** (há opção de acesso temporário).

Guarde a conexão em um arquivo fora do repositório, para a senha não ficar no histórico do terminal:

```bash
mkdir -p ~/oficina-backup && chmod 700 ~/oficina-backup && cd ~/oficina-backup
(umask 077; "${EDITOR:-nano}" atlas.yaml)
# conteúdo: uri: "mongodb+srv://USUARIO_DE_BACKUP:SENHA@SEU_CLUSTER.mongodb.net/"
```

Faça a cópia fora do horário de uso: ela não congela o banco, e gravações durante a cópia podem
sair pela metade.

```bash
cd ~/oficina-backup && umask 077
arquivo=oficina-$(date +%F).gz
docker run --rm --user "$(id -u):$(id -g)" -v "$PWD:/backup" \
  --entrypoint mongodump mongo:8 --config=/backup/atlas.yaml \
  --db=oficina_mecanica --gzip --archive="/backup/$arquivo"
```

Guarde outra cópia fora desse computador, sempre criptografada (`gpg --symmetric "$arquivo"`), e
apague as que passarem de 30 dias.

## Teste de restauração

Restaure em um MongoDB local descartável, nunca no banco de produção:

```bash
docker run -d --name restauracao -p 127.0.0.1:27099:27017 mongo:8 --replSet rs0 --bind_ip_all
sleep 5
docker exec restauracao mongosh --quiet --eval \
  "rs.initiate({_id: 'rs0', members: [{_id: 0, host: 'localhost:27017'}]})"
sleep 5
docker exec -i restauracao mongorestore --gzip --archive < "$arquivo"
```

O `mongorestore` deve terminar com `0 document(s) failed to restore`. Depois, na pasta do projeto,
abra o sistema sobre a cópia:

```bash
(cd backend && APP_ENV=development PORT=8080 MONGO_DB=oficina_mecanica \
  MONGO_URI='mongodb://localhost:27099/?directConnection=true' go run ./cmd/api)
make dev-web   # em outro terminal; site em http://localhost:5173
```

Entre com um usuário real e confira a última OS, o saldo do caixa e o total a receber. Ao terminar,
apague a cópia local: `docker rm -f -v restauracao`.

## Restaurar em produção

Substitui os dados atuais: o que foi gravado depois da cópia se perde.

1. Suspenda o serviço no Render, para ninguém gravar durante a troca.
2. Faça uma cópia manual do estado atual, mesmo com defeito.
3. No Atlas pago, restaure pela aba **Backup**. Com a cópia manual, use um usuário com `readWrite`
   no banco (arquivo `atlas-restauracao.yaml`, no mesmo formato):

   ```bash
   docker run --rm --user "$(id -u):$(id -g)" -v "$PWD:/backup" \
     --entrypoint mongorestore mongo:8 --config=/backup/atlas-restauracao.yaml \
     --nsInclude='oficina_mecanica.*' --drop --gzip --archive="/backup/$arquivo"
   ```

4. Reative o serviço, confira `/readyz` e repita a conferência do teste.
5. Apague o usuário e o arquivo usados na restauração.
