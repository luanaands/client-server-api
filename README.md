# API Cliente-Servidor (Go)

Este repositório contém um servidor e um cliente simples em Go que obtêm a cotação USD-BRL.

## Pré-requisitos

- Go (recomendado 1.20+) instalado e disponível no PATH
- Acesso à rede para consultar a API externa

## Preparação

No diretório raiz do projeto, baixe as dependências:

```bash
go mod tidy
```

Isso fará o download de `github.com/glebarez/sqlite` e outras dependências.

## Executando (desenvolvimento)

1. Inicie o servidor (escuta na porta `8080` e expõe `/cotacao`):

PowerShell / Windows:

```powershell
go run server/server.go
```

Unix / bash:

```bash
go run server/server.go
```

2. Em outro terminal, execute o cliente — ele chamará o servidor e escreverá `cotacao.txt`:

PowerShell / Windows:

```powershell
go run client/client.go
```

Unix / bash:

```bash
go run client/client.go
```

## Compilar (opcional)

Compile os executáveis do servidor e do cliente:

```bash
go build -o server.exe ./server
go build -o client.exe ./client
```

Execute os binários gerados (exemplo Windows):

```powershell
.\server.exe
.\client.exe
```

## O que esperar

- O servidor criará (se necessário) um arquivo SQLite `exchange.db` no diretório onde for executado e inserirá registros.
- O cliente criará/atualizará `cotacao.txt` com o último valor `Bid` retornado pelo servidor.
- Certifique-se de que o servidor esteja em execução antes de executar o cliente.

Localização dos arquivos:
- Servidor: `server/server.go`
- Cliente: `client/client.go`
