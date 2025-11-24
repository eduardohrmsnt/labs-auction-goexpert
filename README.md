## Auction Service

Aplicação em Go que expõe APIs para criação de leilões e lançamentos de bids utilizando MongoDB como persistência.

### Pré-requisitos
- Docker 24+
- Docker Compose 2+

### Variáveis de ambiente relevantes
As principais configurações ficam em `cmd/auction/.env`.
- `AUCTION_INTERVAL`: duração de cada leilão (usada tanto para aceitar lances quanto para o fechamento automático). Ex.: `20s`, `5m`.
- `BATCH_INSERT_INTERVAL`, `MAX_BATCH_SIZE`: controlam o comportamento de lote do endpoint de bids.
- `MONGODB_URL`, `MONGODB_DB`: conexão com o MongoDB (o docker-compose já fornece valores padrão).

### Ambiente de desenvolvimento
1. Ajuste `cmd/auction/.env` para refletir seus valores locais (intervalos, volumes, credenciais, etc.).
2. Baixe dependências Go (a raiz do projeto já contém `go.mod`/`go.sum`):
   ```
   go mod download
   ```
3. Suba o MongoDB via Docker Compose:
   ```
   docker-compose up -d mongodb
   ```
4. Inicie a API no modo dev:
   ```
   go run ./cmd/auction
   ```
5. A API estará disponível em `http://localhost:8080`; use `curl`/Postman para testar endpoints como `GET /auction`.
6. Quando terminar, pare a base com `docker-compose down -v` ou apenas `docker-compose stop mongodb`.

### Testando o fluxo completo
1. Com a API e o Mongo rodando (passos acima), crie um leilão:
   ```
   curl -X POST http://localhost:8080/auction -H 'Content-Type: application/json' -d '{"name":"Item A","initial_price":1000,"expires_in":"20s"}'
   ```
2. Liste leilões ativos:
   ```
   curl http://localhost:8080/auction
   ```
3. Capture o `auctionId` e lance bids (talvez com mais de um usuário):
   ```
   curl -X POST http://localhost:8080/bid -H 'Content-Type: application/json' -d '{"auction_id":"<ID>","user_id":"user-123","amount":1200}'
   ```
4. Consulte o vencedor após o tempo definido (`AUCTION_INTERVAL`) ou manualmente:
   ```
   curl http://localhost:8080/auction/winner/<ID>
   ```
5. Verifique o histórico de bids:
   ```
   curl http://localhost:8080/bid/<ID>
   ```
6. Repita a partir do passo 1 para testar novos cenários. Use `docker-compose logs mongodb` e a saída do `go run` para acompanhar erros.

### Executando em ambiente local
1. Copie/ajuste o arquivo `cmd/auction/.env` conforme necessário.
2. Suba toda a stack com:
   ```
   docker-compose up --build
   ```
3. A API ficará acessível em `http://localhost:8080`.

### Testes
Execute todos os testes Go localmente antes de abrir PRs:
```
go test ./...
```

