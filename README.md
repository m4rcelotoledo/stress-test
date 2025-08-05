# Stress Test - Ferramenta de Teste de Carga

Uma ferramenta CLI em Go para realizar testes de carga em serviços web, desenvolvida como parte do curso Go Expert.

## Funcionalidades

- Teste de carga com configuração de concorrência
- Relatório detalhado com estatísticas de performance
- Distribuição de códigos de status HTTP
- Execução via Docker

## Parâmetros

- `--url`: URL do serviço a ser testado (obrigatório)
- `--requests`: Número total de requests (padrão: 100)
- `--concurrency`: Número de chamadas simultâneas (padrão: 10)

## Execução Local

```bash
# Compilar
go build -o stress-test .

# Executar
./stress-test --url=https://www.google.com --requests=1000 --concurrency=10
```

## Execução via Docker

### Construir a imagem
```bash
docker build -t stress-test .
```

### Executar o teste
```bash
docker run stress-test --url=https://www.google.com --requests=1000 --concurrency=10
```

## Exemplo de Saída

```
Iniciando teste de carga:
URL: https://www.google.com
Total de requests: 1000
Concorrência: 10
----------------------------------------

========================================
RELATÓRIO DO TESTE DE CARGA
========================================
Tempo total de execução: 2.5s
Total de requests realizados: 1000
Requests com status 200: 985
Taxa de sucesso: 98.50%

Distribuição de códigos de status:
  200: 985 requests
  301: 15 requests
========================================
```

## Arquitetura

### Estrutura do Projeto
```
stress-test/
├── Dockerfile           # Multi-stage build
├── main.go              # Ponto de entrada da aplicação
├── README.md            # Documentação
├── cmd/root.go          # Comando raiz do Cobra com toda a lógica CLI
├── internal/stresstest/ # Lógica principal do teste de carga
├── pkg/report/          # Estruturas de dados e relatórios
```
```

### Padrões Utilizados
- **Worker Pool**: Utiliza goroutines para gerenciar concorrência
- **Channels**: Distribui trabalho e coleta resultados
- **sync.WaitGroup**: Garante que todas as goroutines terminem
- **HTTP Client**: Instância única com timeout para reuso de conexões
- **Separação de Responsabilidades**: Cada pacote tem uma responsabilidade específica

## Testes

```bash
# Executar todos os testes
go test ./...

# Executar testes com coverage
go test -cover ./...

# Executar testes de um pacote específico
go test ./pkg/report
go test ./internal/stresstest
```

## Tecnologias

- Go 1.24
- Cobra CLI Framework
- Docker Multi-stage Build
- Testes unitários com `testing` package
