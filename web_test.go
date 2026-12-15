package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthExato(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if corpo["ok"] != true || corpo["agente"] != "ara652" || corpo["porta"] != float64(6520) {
		t.Errorf("health inesperado: %v", corpo)
	}
}

func TestPaginaEsteira(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	corpo := rec.Body.String()
	for _, trecho := range []string{"esteira", "Importador Universal", "127.0.0.1:6520"} {
		if !strings.Contains(corpo, trecho) {
			t.Errorf("página sem %q", trecho)
		}
	}
}

func TestDemoAPI(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/demo", nil))
	var d saidaDemo
	if err := json.Unmarshal(rec.Body.Bytes(), &d); err != nil {
		t.Fatal(err)
	}
	if d.Plano.Resumo["importar"] != 3 {
		t.Errorf("demo API: %+v", d.Plano.Resumo)
	}
}

func TestPostImportar(t *testing.T) {
	pacote := `{"destino":"crm","chave":"email","mapeamento":{"e_mail":"email"},` +
		`"registros":[{"e_mail":"ANA@exemplo.com","nome":"ana"}]}`
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(
		http.MethodPost, "/api/importar", strings.NewReader(pacote)))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	var plano Plano
	if err := json.Unmarshal(rec.Body.Bytes(), &plano); err != nil {
		t.Fatal(err)
	}
	if plano.Resumo["importar"] != 1 || plano.Itens[0].Chave != "ana@exemplo.com" {
		t.Errorf("plano inesperado: %+v", plano)
	}
}

func TestPostInvalidoERotaDesconhecida(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(
		http.MethodPost, "/api/importar", strings.NewReader("{quebrado")))
	if rec.Code != http.StatusBadRequest {
		t.Errorf("POST quebrado: status %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/nada", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("rota desconhecida: status %d", rec.Code)
	}
}
