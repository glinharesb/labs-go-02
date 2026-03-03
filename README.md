# Labs Go 02 — Fechamento Automático de Leilões

Sistema de leilões em Go com fechamento automático via Goroutines. Quando um leilão é criado, uma goroutine agenda o fechamento após o tempo configurado, atualizando o status no MongoDB para `Completed`.

## Como rodar

```bash
docker compose up --build
```

## Variáveis de ambiente

Configuradas em `cmd/auction/.env`:

| Variável | Descrição | Padrão |
|----------|-----------|--------|
| `AUCTION_INTERVAL` | Duração do leilão (formato Go duration: `20s`, `5m`, `1h`) | `5m` |
| `BATCH_INSERT_INTERVAL` | Intervalo de batch insert de bids | `20s` |
| `MAX_BATCH_SIZE` | Tamanho máximo do batch de bids | `4` |
| `MONGODB_URL` | URL de conexão do MongoDB | - |
| `MONGODB_DB` | Nome do banco | `auctions` |

## Endpoints

```bash
# Criar leilão
curl -X POST http://localhost:8080/auction \
  -H 'Content-Type: application/json' \
  -d '{"product_name":"Notebook","category":"Electronics","description":"Notebook Dell Inspiron 15","condition":1}'

# Listar leilões
curl http://localhost:8080/auction

# Buscar leilão por ID
curl http://localhost:8080/auction/{id}

# Criar lance
curl -X POST http://localhost:8080/bid \
  -H 'Content-Type: application/json' \
  -d '{"user_id":"user-uuid","auction_id":"auction-uuid","amount":100.50}'

# Buscar lances de um leilão
curl http://localhost:8080/bid/{auctionId}

# Buscar vencedor
curl http://localhost:8080/auction/winner/{auctionId}
```

## Fechamento automático

Ao criar um leilão, uma goroutine é agendada via `time.AfterFunc` com a duração definida em `AUCTION_INTERVAL`. Quando o tempo expira, o status do leilão é atualizado para `Completed` no MongoDB automaticamente.

A implementação está em `internal/infra/database/auction/create_auction.go`.

## Testes

O teste automatizado valida que o leilão fecha automaticamente após o intervalo configurado:

```bash
go test ./internal/infra/database/auction/ -v -timeout 60s
```

O teste usa `testcontainers-go` para subir um MongoDB temporário, cria um leilão com intervalo de 2s, aguarda 4s e verifica que o status mudou para `Completed`.
