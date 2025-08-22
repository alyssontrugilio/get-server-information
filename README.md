# Get Server Information

Uma aplicação CLI em Go para buscar informações de servidores, como endereços IP e nomes de servidores DNS.

## Pré-requisitos

- Go 1.24.5 ou superior
- Acesso à internet para resolver os nomes de domínio

## Instalação

1. Clone o repositório:

```bash
git clone git@github.com:alyssontrugilio/get-server-information.git
cd get-server-information
```

2. Instale as dependências:

```bash
go mod download
```

3. Compile o projeto:

```bash
go build
```

## Como Usar

A aplicação possui dois comandos principais:

### Buscar IPs de um host

```bash
./get-server-information ip --host exemplo.com
```

Se nenhum host for especificado, o padrão será "google.com":

```bash
./get-server-information ip
```

### Buscar Servidores DNS

```bash
./get-server-information server --host exemplo.com
```

Se nenhum host for especificado, o padrão será "google.com":

```bash
./get-server-information server
```

## Flags Disponíveis

- `--host`: Especifica o host a ser consultado (padrão: "google.com")

## Exemplos de Uso

1. Buscar IPs do Google:

```bash
./get-server-information ip
```

2. Buscar IPs de um site específico:

```bash
./get-server-information ip --host github.com
```

3. Buscar servidores DNS do Google:

```bash
./get-server-information server
```

4. Buscar servidores DNS de um site específico:

```bash
./get-server-information server --host github.com
```

## Estrutura do Projeto

- `main.go`: Ponto de entrada da aplicação
- `app/app.go`: Contém a lógica principal da aplicação
- `go.mod` e `go.sum`: Arquivos de gerenciamento de dependências

## Dependências

- [github.com/urfave/cli](https://github.com/urfave/cli): Framework para criação de aplicações CLI
