# ARA 652 — Importador Universal

![Demonstração do ARA 652](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="Logo: mala na esteira de bagagem">

**Dados antigos entrando limpos no serviço novo — cada mala conferida, etiquetada e sem duplicar.**

O sistema velho exportou os contatos com nomes de campo próprios, e-mail
em caixa alta, telefone sem formato, data em `dd/mm/aaaa` e saldo em
`1.234,56`. O ARA 652 recebe esse lote legado, **mapeia os campos,
limpa e normaliza cada valor, valida tudo** e devolve um **plano de
importação idempotente**: o que importar, o que ignorar (já existe ou
duplicado) e o que rejeitar — sempre com o motivo. É Go só com
biblioteca padrão, local e privado: importar de verdade no serviço novo,
com as suas credenciais, é passo seu.

## O que ele faz

- **Mapeamento de campos** — `nome_completo → nome`, `e_mail → email`,
  `fone → telefone`… campo sem mapa mantém o nome.
- **Limpeza e normalização** — espaços aparados e colapsados, nome em
  caixa de título (respeitando *de/da/do*), e-mail minúsculo, telefone
  brasileiro formatado (`+55 41 98765-4321` → `(41) 98765-4321`), CPF
  formatado, datas virando ISO (`12/03/1990` → `1990-03-12`), números
  brasileiros (`1.234,56` → `1234.56`) e sim/não virando `true/false`.
- **Validação honesta** — e-mail, CPF com dígitos verificadores,
  telefone, data e número são conferidos; rejeitado sempre traz o
  motivo (`CPF inválido: "111.111.111-11"`).
- **Plano idempotente** — deduplicação pela chave escolhida: já existe
  no destino → ignorar; duplicado idêntico no lote → ignorar; duplicado
  com dados diferentes → rejeitar para você decidir. Cada importação
  ganha uma **chave de idempotência** (SHA-256 de destino + chave +
  conteúdo limpo). Rodar de novo, com os importados em `existentes`,
  importa **zero**.
- **Zero rede** — demo, testes e CI são 100% offline, com simulação
  local rotulada e dados fictícios.

## Demonstração (valores conferidos)

A demo passa um lote legado de 8 contatos rumo ao `contatos-crm`
(mesmo pacote de `exemplo/importacao-exemplo.json`):

```console
$ ./bin/ara652 demo
$ ./bin/ara652 importar exemplo/importacao-exemplo.json
```

Resultado: **3 para importar** (Ana, Bruno e Gabi — a Ana entra limpa:
`Ana Ribeiro`, `(41) 98765-4321`, `1990-03-12`, saldo `1234.56`),
**1 ignorado por já existir** (Clara), **1 duplicado idêntico** (a
segunda Ana, que depois da limpeza é igual à primeira) e **3 rejeitados
com motivo**: e-mail inválido do Diego, nome obrigatório ausente da
Elisa e CPF inválido do Fábio.

![Interface: esteira de bagagem com as malas do lote](assets/print.png)

![Gráfico da demo](assets/grafico.svg)

## Como rodar

Pré-requisito: Go 1.22+. Sem dependências externas.

```bash
./bin/ara652 demo                                   # simulação local offline
./bin/ara652 importar exemplo/importacao-exemplo.json
./bin/ara652 grafico                                # regenera assets/grafico.svg
./bin/ara652 serve                                  # http://127.0.0.1:6520
./bin/ara652 --version
```

O pacote de importação é um JSON com `destino`, `chave` (campo de
deduplicação), `mapeamento` (legado → novo), `obrigatorios`,
`existentes` (chaves que já estão no destino) e `registros`.

## Interface web

`./bin/ara652 serve` liga a esteira de bagagem em
**http://127.0.0.1:6520** (somente localhost): painel de chegadas,
malas coloridas andando na cinta com etiqueta de destino e o balcão de
conferência com o plano item a item. Cole outro pacote legado e passe
pela esteira sem gravar nada.

API JSON local:

| Rota | O que devolve |
|---|---|
| `GET /api/health` | `{"ok": true, "agente": "ara652", "porta": 6520}` |
| `GET /api/demo` | o plano completo do lote da demo |
| `POST /api/importar` | corpo = pacote JSON → plano idempotente classificado |

## Testes

```bash
make test    # go vet + go test: limpeza, validação, idempotência, web
make check   # testes + grafico byte a byte + demo + importar no exemplo
```

## Privacidade

Local e privado por construção: o lote é lido do seu disco, a interface
escuta só em `127.0.0.1` e nenhuma rede é acessada. O agente só
**planeja** — quem grava no serviço novo é você, com as suas
credenciais e no seu ritmo.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
