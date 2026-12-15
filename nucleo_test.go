package main

import (
	"strings"
	"testing"
)

func TestLimpezaDeCampos(t *testing.T) {
	casos := []struct{ campo, bruto, esperado string }{
		{"email", " ANA@Exemplo.com ", "ana@exemplo.com"},
		{"nome", "  ana   de souza ", "Ana de Souza"},
		{"telefone", "+55 41 98765-4321", "(41) 98765-4321"},
		{"telefone", "8134567890", "(81) 3456-7890"},
		{"cpf", "52998224725", "529.982.247-25"},
		{"data_nascimento", "12/03/1990", "1990-03-12"},
		{"saldo", "1.234,56", "1234.56"},
		{"saldo", "R$ 89,90", "89.90"},
		{"aceita_email", "sim", "true"},
		{"ativo", "não", "false"},
	}
	for _, c := range casos {
		valor, problema := limparCampo(c.campo, c.bruto)
		if problema != "" || valor != c.esperado {
			t.Errorf("%s %q -> %q (%q), esperava %q", c.campo, c.bruto, valor, problema, c.esperado)
		}
	}
}

func TestCamposInvalidos(t *testing.T) {
	for _, c := range []struct{ campo, bruto string }{
		{"email", "sem-arroba"},
		{"cpf", "111.111.111-11"},
		{"cpf", "123.456.789-00"},
		{"telefone", "123"},
		{"data_nascimento", "31/02/1990"},
		{"saldo", "abc"},
	} {
		if _, problema := limparCampo(c.campo, c.bruto); problema == "" {
			t.Errorf("%s %q deveria ser inválido", c.campo, c.bruto)
		}
	}
}

func TestPlanoDaDemo(t *testing.T) {
	plano := demo().Plano
	esperado := map[string]int{"importar": 3, "ignorar_ja_existe": 1,
		"ignorar_duplicado": 1, "rejeitar": 3}
	for acao, n := range esperado {
		if plano.Resumo[acao] != n {
			t.Errorf("resumo[%s]=%d, esperava %d (plano: %+v)", acao, plano.Resumo[acao], n, plano.Resumo)
		}
	}
	ana := plano.Itens[0]
	if ana.Acao != "importar" || ana.Registro["nome"] != "Ana Ribeiro" ||
		ana.Registro["telefone"] != "(41) 98765-4321" ||
		ana.Registro["data_nascimento"] != "1990-03-12" ||
		ana.Registro["saldo"] != "1234.56" {
		t.Errorf("registro da Ana mal limpo: %+v", ana)
	}
	if ana.ChaveIdempotencia == "" {
		t.Error("importar precisa de chave de idempotência")
	}
	for _, item := range plano.Itens {
		if item.Acao == "rejeitar" && item.Motivo == "" {
			t.Errorf("rejeitado sem motivo: %+v", item)
		}
	}
}

func TestIdempotenciaRodarDeNovoImportaZero(t *testing.T) {
	entrada := entradaDemo()
	primeiro, err := planejar(entrada)
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range primeiro.Itens {
		if item.Acao == "importar" {
			entrada.Existentes = append(entrada.Existentes, item.Chave)
		}
	}
	segundo, err := planejar(entrada)
	if err != nil {
		t.Fatal(err)
	}
	if segundo.Resumo["importar"] != 0 {
		t.Errorf("segunda rodada importou %d, esperava 0", segundo.Resumo["importar"])
	}
}

func TestDuplicadoComDadosDiferentesRejeita(t *testing.T) {
	plano, err := planejar(Entrada{
		Destino: "x", Chave: "email",
		Registros: []map[string]any{
			{"email": "a@exemplo.com", "nome": "Ana"},
			{"email": "a@exemplo.com", "nome": "Outra Ana"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if plano.Itens[1].Acao != "rejeitar" ||
		!strings.Contains(plano.Itens[1].Motivo, "duplicado") {
		t.Errorf("esperava rejeitar duplicado divergente: %+v", plano.Itens[1])
	}
}

func TestErrosDeEntrada(t *testing.T) {
	if _, err := planejar(Entrada{Registros: []map[string]any{{"a": 1}}}); err == nil {
		t.Error("sem chave deveria falhar")
	}
	if _, err := planejar(Entrada{Chave: "email"}); err == nil {
		t.Error("sem registros deveria falhar")
	}
	if _, err := analisarJSON([]byte("{quebrado")); err == nil {
		t.Error("JSON quebrado deveria falhar")
	}
}

func TestDemoEGraficoDeterministicos(t *testing.T) {
	if graficoSVG() != graficoSVG() {
		t.Error("gráfico não determinístico")
	}
	if !strings.Contains(graficoSVG(), "ARA 652") {
		t.Error("gráfico sem título")
	}
	d := demo()
	if d.Plano.Total != 8 || d.Rotulo == "" {
		t.Errorf("demo inesperada: %+v", d.Plano.Resumo)
	}
}
