package main

// ARA 652 — Importador Universal: núcleo local (só biblioteca padrão).
// Dados legados entram limpos no serviço novo: mapeamento de campos,
// limpeza/normalização, validação com rejeitados explicados e plano de
// importação idempotente (rodar de novo não duplica nada).

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

const versao = "1.0.0"
const portaPadrao = 6520
const dataReferencia = "2026-12-15"

// Entrada é o pacote de importação: de onde os campos vêm, para onde
// vão, o que é obrigatório, qual é a chave e o que já existe no destino.
type Entrada struct {
	Destino      string            `json:"destino"`
	Chave        string            `json:"chave"`
	Mapeamento   map[string]string `json:"mapeamento"`
	Obrigatorios []string          `json:"obrigatorios"`
	Existentes   []string          `json:"existentes"`
	Registros    []map[string]any  `json:"registros"`
}

type ItemPlano struct {
	Indice            int               `json:"indice"`
	Chave             string            `json:"chave"`
	Acao              string            `json:"acao"` // importar|ignorar_ja_existe|ignorar_duplicado|rejeitar
	Motivo            string            `json:"motivo"`
	ChaveIdempotencia string            `json:"chave_idempotencia,omitempty"`
	Registro          map[string]string `json:"registro,omitempty"`
}

type Plano struct {
	Destino string         `json:"destino"`
	Total   int            `json:"total"`
	Resumo  map[string]int `json:"resumo"`
	Itens   []ItemPlano    `json:"itens"`
	Nota    string         `json:"nota"`
}

var (
	reEmail   = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]{2,}$`)
	reEspacos = regexp.MustCompile(`\s+`)
)

func textoDe(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case bool:
		if t {
			return "true"
		}
		return "false"
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	default:
		b, _ := json.Marshal(t)
		return string(b)
	}
}

func soDigitos(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func tituloCaso(s string) string {
	particulas := map[string]bool{"de": true, "da": true, "do": true,
		"das": true, "dos": true, "e": true}
	palavras := strings.Fields(strings.ToLower(s))
	for i, p := range palavras {
		if i > 0 && particulas[p] {
			continue
		}
		runas := []rune(p)
		if len(runas) > 0 {
			runas[0] = unicode.ToUpper(runas[0])
		}
		palavras[i] = string(runas)
	}
	return strings.Join(palavras, " ")
}

// cpfValido confere os dois dígitos verificadores (e recusa repetidos).
func cpfValido(digitos string) bool {
	if len(digitos) != 11 {
		return false
	}
	igual := true
	for i := 1; i < 11; i++ {
		if digitos[i] != digitos[0] {
			igual = false
		}
	}
	if igual {
		return false
	}
	for _, corte := range []int{9, 10} {
		soma := 0
		for i := 0; i < corte; i++ {
			soma += int(digitos[i]-'0') * (corte + 1 - i)
		}
		resto := (soma * 10) % 11
		if resto == 10 {
			resto = 0
		}
		if resto != int(digitos[corte]-'0') {
			return false
		}
	}
	return true
}

func formatarCPF(d string) string {
	return d[0:3] + "." + d[3:6] + "." + d[6:9] + "-" + d[9:11]
}

func formatarTelefone(d string) (string, bool) {
	if strings.HasPrefix(d, "55") && len(d) > 11 {
		d = d[2:]
	}
	switch len(d) {
	case 11:
		return "(" + d[0:2] + ") " + d[2:7] + "-" + d[7:11], true
	case 10:
		return "(" + d[0:2] + ") " + d[2:6] + "-" + d[6:10], true
	}
	return "", false
}

func parseData(s string) (string, bool) {
	for _, layout := range []string{"2006-01-02", "02/01/2006", "02-01-2006",
		"2006/01/02", "02/01/06"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.Format("2006-01-02"), true
		}
	}
	return "", false
}

// parseNumeroBR aceita "1.234,56", "89,90", "89.90" e números JSON.
func parseNumeroBR(s string) (float64, bool) {
	s = strings.TrimSpace(strings.ReplaceAll(s, "R$", ""))
	if strings.Contains(s, ",") {
		s = strings.ReplaceAll(s, ".", "")
		s = strings.Replace(s, ",", ".", 1)
	}
	n, err := strconv.ParseFloat(s, 64)
	return n, err == nil
}

// limparCampo normaliza um valor conforme o campo de destino e devolve
// o problema encontrado ("" se estiver tudo bem).
func limparCampo(campo, bruto string) (string, string) {
	valor := reEspacos.ReplaceAllString(strings.TrimSpace(bruto), " ")
	if valor == "" {
		return "", ""
	}
	switch {
	case strings.HasPrefix(campo, "ativo") || strings.HasPrefix(campo, "aceita"):
		switch strings.ToLower(valor) {
		case "sim", "s", "true", "1", "yes":
			valor = "true"
		case "não", "nao", "n", "false", "0", "no":
			valor = "false"
		default:
			return valor, fmt.Sprintf("sim/não inválido em %s: %q", campo, bruto)
		}
	case campo == "email" || strings.HasSuffix(campo, "_email"):
		valor = strings.ToLower(valor)
		if !reEmail.MatchString(valor) {
			return valor, fmt.Sprintf("e-mail inválido: %q", bruto)
		}
	case campo == "cpf":
		d := soDigitos(valor)
		if !cpfValido(d) {
			return valor, fmt.Sprintf("CPF inválido: %q", bruto)
		}
		valor = formatarCPF(d)
	case campo == "telefone" || campo == "celular" || campo == "fone":
		formatado, ok := formatarTelefone(soDigitos(valor))
		if !ok {
			return valor, fmt.Sprintf("telefone inválido: %q", bruto)
		}
		valor = formatado
	case campo == "data" || strings.HasPrefix(campo, "data_") ||
		strings.HasSuffix(campo, "_data") || campo == "nascimento":
		iso, ok := parseData(valor)
		if !ok {
			return valor, fmt.Sprintf("data inválida: %q", bruto)
		}
		valor = iso
	case campo == "valor" || campo == "preco" || campo == "saldo" ||
		strings.HasPrefix(campo, "valor_"):
		n, ok := parseNumeroBR(valor)
		if !ok {
			return valor, fmt.Sprintf("número inválido em %s: %q", campo, bruto)
		}
		valor = strconv.FormatFloat(n, 'f', 2, 64)
	case campo == "nome" || campo == "cidade" || strings.HasSuffix(campo, "_nome"):
		valor = tituloCaso(valor)
	}
	return valor, ""
}

func canonico(registro map[string]string) string {
	chaves := make([]string, 0, len(registro))
	for k := range registro {
		chaves = append(chaves, k)
	}
	sort.Strings(chaves)
	partes := make([]string, 0, len(chaves))
	for _, k := range chaves {
		partes = append(partes, k+"="+registro[k])
	}
	return strings.Join(partes, "\x00")
}

func chaveIdempotencia(destino, chave, canon string) string {
	soma := sha256.Sum256([]byte(destino + "\x00" + chave + "\x00" + canon))
	return hex.EncodeToString(soma[:])[:16]
}

func normalizarChave(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// planejar monta o plano idempotente: importar só o que é novo e válido;
// o que já existe no destino ou se repete no lote é ignorado (rodar o
// plano de novo, com os importados em "existentes", importa zero).
func planejar(entrada Entrada) (Plano, error) {
	if strings.TrimSpace(entrada.Chave) == "" {
		return Plano{}, fmt.Errorf("informe a 'chave' de deduplicação (ex.: email)")
	}
	if len(entrada.Registros) == 0 {
		return Plano{}, fmt.Errorf("nenhum registro para importar")
	}
	destino := strings.TrimSpace(entrada.Destino)
	if destino == "" {
		destino = "destino"
	}
	existentes := map[string]bool{}
	for _, e := range entrada.Existentes {
		existentes[normalizarChave(e)] = true
	}
	plano := Plano{
		Destino: destino,
		Total:   len(entrada.Registros),
		Resumo: map[string]int{"importar": 0, "ignorar_ja_existe": 0,
			"ignorar_duplicado": 0, "rejeitar": 0},
		Nota: "plano idempotente: após importar, inclua as chaves importadas " +
			"em 'existentes' e rodar de novo importa zero; nada foi gravado aqui",
	}
	vistos := map[string]string{} // chave -> canônico do primeiro
	for i, bruto := range entrada.Registros {
		limpo := map[string]string{}
		var problemas []string
		// Mapeamento legado -> novo; campo sem mapa mantém o nome.
		campos := make([]string, 0, len(bruto))
		for k := range bruto {
			campos = append(campos, k)
		}
		sort.Strings(campos)
		for _, origem := range campos {
			destinoCampo := entrada.Mapeamento[origem]
			if destinoCampo == "" {
				destinoCampo = origem
			}
			valor, problema := limparCampo(destinoCampo, textoDe(bruto[origem]))
			if problema != "" {
				problemas = append(problemas, problema)
			}
			if valor != "" {
				limpo[destinoCampo] = valor
			}
		}
		for _, obrigatorio := range entrada.Obrigatorios {
			if limpo[obrigatorio] == "" {
				problemas = append(problemas,
					fmt.Sprintf("campo obrigatório ausente: %s", obrigatorio))
			}
		}
		chave := normalizarChave(limpo[entrada.Chave])
		if chave == "" && len(problemas) == 0 {
			problemas = append(problemas,
				fmt.Sprintf("chave de deduplicação ausente: %s", entrada.Chave))
		}
		item := ItemPlano{Indice: i, Chave: chave}
		switch {
		case len(problemas) > 0:
			item.Acao = "rejeitar"
			item.Motivo = strings.Join(problemas, "; ")
		case existentes[chave]:
			item.Acao = "ignorar_ja_existe"
			item.Motivo = "já existe no destino (idempotência)"
			item.Registro = limpo
		case vistos[chave] != "" && vistos[chave] == canonico(limpo):
			item.Acao = "ignorar_duplicado"
			item.Motivo = "duplicado idêntico dentro do lote"
			item.Registro = limpo
		case vistos[chave] != "":
			item.Acao = "rejeitar"
			item.Motivo = "duplicado no lote com dados diferentes do primeiro — decida você"
		default:
			item.Acao = "importar"
			item.Motivo = "novo e válido"
			item.Registro = limpo
			item.ChaveIdempotencia = chaveIdempotencia(destino, chave, canonico(limpo))
			vistos[chave] = canonico(limpo)
		}
		plano.Resumo[item.Acao]++
		plano.Itens = append(plano.Itens, item)
	}
	return plano, nil
}

func analisarJSON(dados []byte) (Plano, error) {
	var entrada Entrada
	if err := json.Unmarshal(dados, &entrada); err != nil {
		return Plano{}, fmt.Errorf("JSON de importação inválido: %w", err)
	}
	return planejar(entrada)
}
