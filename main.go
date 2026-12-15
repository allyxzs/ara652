package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

const ajuda = `ARA 652 — Importador Universal
Dados antigos entrando limpos no serviço novo: mapeamento, limpeza,
validação e plano idempotente na esteira de bagagem.

Uso:
  ara652 demo                          ensaio determinístico offline (lote legado fictício)
  ara652 importar <pacote.json>        plano de importação do pacote (JSON)
  ara652 grafico [arquivo]             barras do lote da demo em SVG
                                       (padrão: assets/grafico.svg)
  ara652 serve [--porta N]             esteira web em http://127.0.0.1:6520
  ara652 --version                     mostra a versão
  ara652 --help                        esta ajuda

O pacote JSON traz destino, chave, mapeamento (legado -> novo),
obrigatorios, existentes (chaves já no destino) e registros. O plano
classifica cada registro: importar, ignorar (já existe/duplicado) ou
rejeitar com motivo. Nada é gravado nem enviado: importar de verdade
no serviço novo, com as credenciais suas, é passo seu.
`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		io.WriteString(os.Stdout, ajuda)
		return
	}
	switch args[0] {
	case "help", "-h", "--help", "ajuda":
		io.WriteString(os.Stdout, ajuda)
	case "versao", "--version", "-v", "version":
		fmt.Printf("ara652 %s\n", versao)
	case "demo":
		imprimirJSON(demo())
	case "importar", "plano":
		if len(args) < 2 {
			falhar(fmt.Errorf("informe o pacote JSON (ex.: exemplo/importacao-exemplo.json)"))
		}
		dados, err := os.ReadFile(args[1])
		if err != nil {
			falhar(err)
		}
		plano, err := analisarJSON(dados)
		if err != nil {
			falhar(err)
		}
		imprimirJSON(plano)
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(graficoSVG()), 0o644); err != nil {
			falhar(err)
		}
		fmt.Printf("gráfico gravado em %s\n", destino)
	case "serve", "servir":
		porta := portaPadrao
		resto := args[1:]
		for i, a := range resto {
			if a == "--porta" && i+1 < len(resto) {
				if _, err := fmt.Sscanf(resto[i+1], "%d", &porta); err != nil {
					falhar(fmt.Errorf("porta inválida: %s", resto[i+1]))
				}
			}
		}
		if porta < 1 || porta > 65535 {
			falhar(fmt.Errorf("porta inválida: %d", porta))
		}
		if err := servir(porta); err != nil {
			falhar(err)
		}
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n\n%s", args[0], ajuda)
		os.Exit(2)
	}
}

func imprimirJSON(valor any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(valor)
}

func falhar(err error) {
	fmt.Fprintln(os.Stderr, "erro:", err)
	os.Exit(1)
}
