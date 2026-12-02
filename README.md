# Clean Architecture: Listagem de Orders

Um único caso de uso `ListOrders` exposto por REST, gRPC e GraphQL.

## Execução

```bash
docker compose up
```

O Compose sobe o MySQL e o RabbitMQ, espera os healthchecks, aplica a migração da tabela `orders` e inicia a aplicação.

## Portas

| Serviço | Porta |
| --- | --- |
| REST (Web) | 8000 |
| gRPC | 50051 |
| GraphQL | 8080 |

- REST: `GET http://localhost:8000/order` e `POST http://localhost:8000/order`
- GraphQL playground: `http://localhost:8080/`
- GraphQL query: `http://localhost:8080/query`

Requisições de exemplo estão em `api.http`.
