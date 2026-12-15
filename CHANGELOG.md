# Changelog

## 1.0.0 — 2026-12-15

- Primeira versão do ARA 652 Importador Universal: mapeamento de campos
  legados, limpeza/normalização (nome, e-mail, telefone BR, CPF com
  dígitos verificadores, datas para ISO, números no formato brasileiro,
  sim/não), validação com rejeitados explicados, deduplicação por chave
  e plano de importação idempotente com chave de idempotência SHA-256.
  Interface web em 127.0.0.1:6520 (esteira de bagagem de aeroporto).
- Demo e testes 100% offline (simulação local rotulada); nenhuma rede.
