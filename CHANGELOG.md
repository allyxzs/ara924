# Changelog

## 1.0.0 — 2026-12-15

- Lançamento do ARA 924 — Saúde de Precisão (Go, só biblioteca padrão).
- Síntese de evidências local: estudos 2×2 com risco relativo (IC 95% pelo
  método log), diferença de risco, NNT e correção de Haldane–Anscombe para
  célula zero.
- Metanálise de efeito fixo (variância inversa) e aleatório
  (DerSimonian–Laird), heterogeneidade (Q de Cochran, I², tau²), diferença
  de risco/NNT combinados e síntese estratificada por subgrupo.
- Honestidade científica: estudos da demonstração fictícios/sintéticos e
  rotulados na CLI, na UI e no README; sem diagnóstico nem recomendação
  médica — aviso explícito em todas as saídas.
- Bancada de laboratório clínico em `127.0.0.1:9240`: gradiente de tubos de
  ensaio, prontuário editável e forest plot desenhado da API local;
  `GET /api/health`, `GET /api/demo`, `POST /api/analisar` (CSV ou JSON).
- CLI `demo` (determinística, offline), `analisar [--json] <csv>`,
  `estudo <a> <n1> <c> <n0>`, `serve`, `grafico`, `versao` e `help`;
  forest plot SVG gerado pelo próprio código, determinístico byte a byte.
