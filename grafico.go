package main

import "fmt"

// graficoSVG: barras do destino de cada mala do lote da demo.
func graficoSVG() string {
	plano := demo().Plano
	barras := []struct {
		rotulo string
		acao   string
		cor    string
	}{
		{"importar (mala nova)", "importar", "#2e7d6b"},
		{"ignorar: já existe", "ignorar_ja_existe", "#3a6ea5"},
		{"ignorar: duplicado", "ignorar_duplicado", "#c9932b"},
		{"rejeitar (com motivo)", "rejeitar", "#b5533c"},
	}
	maior := 1
	for _, b := range barras {
		if plano.Resumo[b.acao] > maior {
			maior = plano.Resumo[b.acao]
		}
	}
	saida := `<svg xmlns="http://www.w3.org/2000/svg" width="760" height="400" viewBox="0 0 760 400" font-family="Verdana, sans-serif">
<rect width="760" height="400" fill="#eef2f4"/>
<text x="40" y="46" font-size="24" fill="#173a4d">ARA 652 — Importador Universal</text>
` + fmt.Sprintf(`<text x="40" y="74" font-size="15" fill="#3d5a6b">demo local: lote legado de %d registros rumo a %s (plano idempotente)</text>
`, plano.Total, plano.Destino)
	y := 108
	for _, b := range barras {
		valor := plano.Resumo[b.acao]
		largura := 380 * valor / maior
		saida += fmt.Sprintf(
			"<text x=\"40\" y=\"%d\" font-size=\"15\" fill=\"#22303a\">%s</text>"+
				"<rect x=\"280\" y=\"%d\" width=\"%d\" height=\"26\" rx=\"6\" fill=\"%s\"/>"+
				"<text x=\"%d\" y=\"%d\" font-size=\"15\" fill=\"#22303a\">%d</text>\n",
			y+18, b.rotulo, y, largura, b.cor, 292+largura, y+18, valor)
		y += 46
	}
	saida += fmt.Sprintf(
		"<rect x=\"40\" y=\"%d\" width=\"680\" height=\"44\" rx=\"8\" fill=\"#37474f\"/>"+
			"<text x=\"58\" y=\"%d\" font-size=\"15\" fill=\"#eceff1\">rodar de novo importa zero · "+
			"rejeitado sempre com motivo</text>\n</svg>\n", y+14, y+42)
	return saida
}
