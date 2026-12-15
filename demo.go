package main

// Demo determinística offline: lote legado fictício entrando no CRM novo.

func entradaDemo() Entrada {
	return Entrada{
		Destino: "contatos-crm",
		Chave:   "email",
		Mapeamento: map[string]string{
			"nome_completo": "nome",
			"e_mail":        "email",
			"fone":          "telefone",
			"nascimento":    "data_nascimento",
			"saldo_conta":   "saldo",
		},
		Obrigatorios: []string{"nome", "email"},
		Existentes:   []string{"clara@exemplo.com"},
		Registros: []map[string]any{
			{"nome_completo": "  ana   ribeiro ", "e_mail": "ANA@Exemplo.com",
				"fone": "+55 41 98765-4321", "cpf": "52998224725",
				"nascimento": "12/03/1990", "saldo_conta": "1.234,56"},
			{"nome_completo": "Bruno Sales", "e_mail": "bruno@exemplo.com",
				"fone": "8134567890", "nascimento": "1985-07-04",
				"saldo_conta": "89,90"},
			{"nome_completo": "Clara Nunes", "e_mail": "clara@exemplo.com",
				"fone": "91987651234"},
			{"nome_completo": "Ana Ribeiro", "e_mail": "ana@exemplo.com",
				"fone": "(41) 98765-4321", "cpf": "529.982.247-25",
				"nascimento": "1990-03-12", "saldo_conta": 1234.56},
			{"nome_completo": "Diego Prado", "e_mail": "diego-sem-arroba",
				"fone": "62987654321"},
			{"e_mail": "elisa@exemplo.com", "fone": "11912345678"},
			{"nome_completo": "Fábio Melo", "e_mail": "fabio@exemplo.com",
				"cpf": "111.111.111-11"},
			{"nome_completo": "gabi souza", "e_mail": "GABI@exemplo.com",
				"nascimento": "30/11/1998", "saldo_conta": 250.0},
		},
	}
}

type saidaDemo struct {
	Agente         string `json:"agente"`
	Rotulo         string `json:"rotulo"`
	DataReferencia string `json:"data_referencia"`
	Plano          Plano  `json:"plano"`
}

func demo() saidaDemo {
	plano, err := planejar(entradaDemo())
	if err != nil {
		panic(err) // demo embutida é válida por construção (testada)
	}
	return saidaDemo{
		Agente:         "ara652",
		Rotulo:         "simulação local (dados fictícios)",
		DataReferencia: dataReferencia,
		Plano:          plano,
	}
}
