# ARA 924 — Saúde de Precisão

![Demonstração do ARA 924](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="Logo do ARA 924: tubo de ensaio ao lado de um forest plot">

> **A bancada onde a evidência ferve devagar: cada estudo é um tubo, cada síntese é um laudo.**

Metanálise clássica, 100% local e só com a biblioteca padrão do Go: você
fornece estudos em tabelas 2×2 (eventos/total na intervenção × controle) e a
bancada devolve risco relativo com IC 95%, diferença de risco, NNT, efeito
combinado fixo e aleatório, heterogeneidade e a síntese por estrato — com
forest plot desenhado pelo próprio código.

> ⚠️ **Honestidade primeiro:** os estudos da demonstração são
> **fictícios/sintéticos** (um "Composto Alfa" imaginário, marcador
> imaginário), rotulados como tal na interface, na CLI e neste README.
> Esta ferramenta **não faz diagnóstico, não recomenda tratamento** e não
> substitui avaliação médica. Ela só faz estatística sobre números que
> você fornece. Nada sai da sua máquina: sem nuvem, sem rede externa, sem
> dependências.

![Bancada de laboratório clínico do ARA 924](assets/print.png)

## O que faz

Para cada estudo (tabela 2×2):

- **Risco relativo (RR)** com IC 95% pelo método log
  (EP do log RR = √(1/a − 1/n₁ + 1/c − 1/n₀));
- **Diferença de risco** com IC 95% e **NNT** = 1/|diferença|, com a direção
  (`beneficio`/`dano`/`nulo`);
- **Correção de Haldane–Anscombe** (+0,5 em todas as células) quando alguma
  célula é zero, sinalizada no resultado.

Para o conjunto de estudos (metanálise):

- **Efeito fixo** por variância inversa e **efeito aleatório de
  DerSimonian–Laird**, ambos com IC 95%, z e p bilateral;
- **Heterogeneidade**: Q de Cochran, I² (%) e tau²;
- **Diferença de risco combinada** e **NNT combinado**;
- **Estratificação**: a mesma síntese repetida por estrato (ex.:
  `marcador+` × `marcador-`) — o coração da "precisão": o efeito muda
  conforme o subgrupo?
- **Forest plot** em SVG (escala log, quadrado ∝ peso, losango do combinado),
  gerado pelo próprio código e determinístico byte a byte.

## Exemplo real (a demonstração)

```console
$ ./bin/ara924 demo
ARA 924 — Saúde de Precisão · síntese de evidências (metanálise local)
Estudos FICTÍCIOS/SINTÉTICOS de demonstração — não são dados reais.
Sem diagnóstico nem recomendação médica: só estatística sobre os números fornecidos.

estudo    estrato     intervenção     controle            RR (IC 95%) dif.risco     NNT
Alfa-01   marcador+     18/120       30/118      0.59 (0.35–1.00)     -0.104     9.6
Alfa-02   marcador+     25/200       41/195      0.59 (0.38–0.94)     -0.085    11.7
Alfa-03   marcador+      8/90        19/88       0.41 (0.19–0.89)     -0.127     7.9
Beta-01   marcador-     34/180       38/175      0.87 (0.58–1.32)     -0.028    35.4
Beta-02   marcador-     28/150       30/148      0.92 (0.58–1.46)     -0.016    62.4
Beta-03   marcador-     22/110       17/112      1.32 (0.74–2.34)     +0.048    20.7

Participantes: 1686 (intervenção 850, controle 836) · eventos 135 × 175
Efeito fixo (variância inversa):      RR 0.77 (IC 95% 0.62–0.94), z=-2.52, p=0.0116
Efeito aleatório (DerSimonian–Laird): RR 0.76 (IC 95% 0.57–1.00), z=-1.93, p=0.0535
Heterogeneidade: Q de Cochran = 9.00 (gl=5), I² = 44.4%, tau² = 0.0541
Diferença de risco combinada: -0.052 (IC 95% -0.089 a -0.016) → NNT combinado ≈ 19.1

Por estrato (efeito aleatório DL):
  marcador+  3 estudos · RR 0.56 (IC 95% 0.41–0.76) · I² = 0.0%
  marcador-  3 estudos · RR 0.97 (IC 95% 0.74–1.28) · I² = 0.0%
```

A leitura que a bancada ensina: no conjunto, o RR combinado é 0,76 com
heterogeneidade moderada (I² = 44,4%) — e a estratificação mostra por quê:
nos estudos fictícios `marcador+` o RR é 0,56, enquanto nos `marcador-` é
0,97, praticamente nulo. Média sem estrato esconde a história; mas lembre:
**são números inventados**, não evidência sobre tratamento nenhum.

![Forest plot da demonstração](assets/grafico.svg)

## Como rodar

Requer Go 1.22+ (só biblioteca padrão).

```console
./bin/ara924 demo                              # síntese dos estudos fictícios
./bin/ara924 analisar exemplo/estudos.csv      # metanálise do seu CSV
./bin/ara924 analisar --json exemplo/estudos.csv
./bin/ara924 estudo 10 100 20 100              # um estudo 2×2 único
./bin/ara924 serve                             # bancada web (127.0.0.1:9240)
./bin/ara924 grafico assets/grafico.svg        # forest plot SVG da demo
./bin/ara924 --version
./bin/ara924 --help
```

O estudo único acima devolve: RR 0,50 (IC 95% 0,25–1,01), diferença de risco
−0,100 e NNT 10,0.

### Formato do CSV

```csv
nome,eventos_trat,total_trat,eventos_ctrl,total_ctrl,estrato
Alfa-01,18,120,30,118,marcador+
```

A coluna `estrato` é opcional; linhas começando com `#` são comentários.
Veja [`exemplo/estudos.csv`](exemplo/estudos.csv) — o mesmo arquivo que a
demo e os testes usam.

## Interface web

`./bin/ara924 serve` sobe a bancada em <http://127.0.0.1:9240> (só
localhost): gradiente de tubos de ensaio (um por estudo, nível = risco na
intervenção, cor por estrato), prontuário em prancheta com o CSV editável e
o laudo com forest plot desenhado a partir da resposta real da API. Edite os
números, clique em **Sintetizar evidências** e tubos, tabela e gráfico se
atualizam. O carimbo de honestidade fica visível o tempo todo.

## API JSON

| Rota | Método | Descrição |
|---|---|---|
| `/` | GET | bancada web |
| `/api/health` | GET | `{"status":"ok","agente":"ara924",...}` |
| `/api/demo` | GET | síntese completa dos estudos fictícios |
| `/api/analisar` | POST | `{"csv":"..."}` ou `{"estudos":[...]}` → síntese |

Erros voltam como `{"erro":"..."}` com 400 (entrada inválida), 404 (rota
desconhecida) ou 405 (método errado). Toda resposta da API traz o campo
`aviso` com o lembrete de que não há diagnóstico nem recomendação médica.

## Testes

```console
make test    # go vet + go test ./... -count=1
make check   # testes + grafico byte a byte + demo + analisar o exemplo
```

Os testes cobrem o núcleo (RR/IC/NNT conferidos à mão, célula zero,
heterogeneidade alta, estudos idênticos), o CSV do exemplo, a CLI
(`analisar`/`estudo`), o gráfico determinístico e o servidor
(health, demo, analisar via CSV e JSON, erros 400/404/405).

## Privacidade

Tudo roda na sua máquina: o servidor escuta só em `127.0.0.1`, não há
chamadas de rede, telemetria nem gravação dos estudos analisados. Se você
colar dados de estudos reais, eles nunca saem do processo local.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
