# Stress Test CLI

Ferramenta de linha de comando para teste de carga em serviços web.

## Parâmetros

| Parâmetro | Descrição | Obrigatório |
|---|---|---|
| `--url` | URL do serviço a ser testado | Sim |
| `--requests` | Número total de requisições | Sim |
| `--concurrency` | Número de chamadas simultâneas | Sim |

## Execução via Docker

### Build da imagem

```bash
docker build -t stress-test .
```

### Executar o teste

```bash
docker run stress-test --url=http://google.com --requests=1000 --concurrency=10
```

### Exemplo de saída

```
========================================
         STRESS TEST - RELATÓRIO
========================================
Tempo total:          3.421s
Total de requisições: 1000
Requisições com 200:  987
Erros de rede:        3

Distribuição de status:
  200: 987
  404: 8
  500: 2
========================================
```

## Execução local

### Pré-requisitos

- Go 1.24+

### Build

```bash
go build -o stress-test .
```

### Executar

```bash
./stress-test --url=http://google.com --requests=1000 --concurrency=10
```

Ou diretamente com `go run`:

```bash
go run main.go --url=http://google.com --requests=1000 --concurrency=10
```
