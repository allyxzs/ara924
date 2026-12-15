package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"
)

// Estudo é uma tabela 2x2: eventos/total no grupo intervenção e no controle.
// Estrato é um rótulo opcional (ex.: "marcador+") para análise estratificada.
type Estudo struct {
	Nome        string `json:"nome"`
	EventosTrat int    `json:"eventos_trat"`
	TotalTrat   int    `json:"total_trat"`
	EventosCtrl int    `json:"eventos_ctrl"`
	TotalCtrl   int    `json:"total_ctrl"`
	Estrato     string `json:"estrato,omitempty"`
}

// ResultadoEstudo traz as medidas de efeito de um estudo.
type ResultadoEstudo struct {
	Nome        string  `json:"nome"`
	Estrato     string  `json:"estrato,omitempty"`
	EventosTrat int     `json:"eventos_trat"`
	TotalTrat   int     `json:"total_trat"`
	EventosCtrl int     `json:"eventos_ctrl"`
	TotalCtrl   int     `json:"total_ctrl"`
	RiscoTrat   float64 `json:"risco_trat"`
	RiscoCtrl   float64 `json:"risco_ctrl"`
	RR          float64 `json:"risco_relativo"`
	RRICInf     float64 `json:"rr_ic95_inf"`
	RRICSup     float64 `json:"rr_ic95_sup"`
	LogRR       float64 `json:"log_rr"`
	SELogRR     float64 `json:"se_log_rr"`
	Diferenca   float64 `json:"diferenca_risco"`
	DRICInf     float64 `json:"dr_ic95_inf"`
	DRICSup     float64 `json:"dr_ic95_sup"`
	// NNT é 1/|diferença de risco|; 0 quando a diferença é zero.
	// Direcao: "beneficio" (menos eventos na intervenção), "dano" ou "nulo".
	NNT       float64 `json:"nnt"`
	Direcao   string  `json:"direcao"`
	Correcao  bool    `json:"correcao_0_5"`
	PesoFixo  float64 `json:"peso_fixo_pct"`
	PesoAleat float64 `json:"peso_aleatorio_pct"`
}

// Combinado é um efeito combinado (fixo ou aleatório) na escala do RR.
type Combinado struct {
	RR    float64 `json:"risco_relativo"`
	ICInf float64 `json:"ic95_inf"`
	ICSup float64 `json:"ic95_sup"`
	SE    float64 `json:"se_log_rr"`
	Z     float64 `json:"z"`
	P     float64 `json:"p_bilateral"`
}

// Sintese é o resultado completo da metanálise.
type Sintese struct {
	Estudos     []ResultadoEstudo `json:"estudos"`
	NEstudos    int               `json:"n_estudos"`
	TotalTrat   int               `json:"total_trat"`
	TotalCtrl   int               `json:"total_ctrl"`
	EventosTrat int               `json:"eventos_trat"`
	EventosCtrl int               `json:"eventos_ctrl"`
	Fixo        Combinado         `json:"efeito_fixo"`
	Aleatorio   Combinado         `json:"efeito_aleatorio_dl"`
	Q           float64           `json:"cochran_q"`
	GL          int               `json:"graus_liberdade"`
	I2          float64           `json:"i2_pct"`
	Tau2        float64           `json:"tau2"`
	// NNT combinado a partir da diferença de risco combinada (efeito fixo,
	// variância inversa). NNTCombinado = 0 se a diferença for zero.
	DRCombinada  float64          `json:"diferenca_risco_combinada"`
	DRICInf      float64          `json:"dr_combinada_ic95_inf"`
	DRICSup      float64          `json:"dr_combinada_ic95_sup"`
	NNTCombinado float64          `json:"nnt_combinado"`
	Estratos     []SinteseEstrato `json:"estratos,omitempty"`
	Aviso        string           `json:"aviso"`
}

// SinteseEstrato é a metanálise restrita a um estrato.
type SinteseEstrato struct {
	Estrato   string    `json:"estrato"`
	NEstudos  int       `json:"n_estudos"`
	Fixo      Combinado `json:"efeito_fixo"`
	Aleatorio Combinado `json:"efeito_aleatorio_dl"`
	I2        float64   `json:"i2_pct"`
}

const avisoHonesto = "Ferramenta de síntese estatística de estudos fornecidos pelo usuário. " +
	"Não faz diagnóstico, não recomenda tratamento e não substitui avaliação médica. " +
	"Os estudos da demonstração são fictícios/sintéticos."

const z95 = 1.959963984540054

func validarEstudo(e Estudo) error {
	if strings.TrimSpace(e.Nome) == "" {
		return fmt.Errorf("estudo sem nome")
	}
	if e.TotalTrat <= 0 || e.TotalCtrl <= 0 {
		return fmt.Errorf("estudo %q: totais devem ser positivos", e.Nome)
	}
	if e.EventosTrat < 0 || e.EventosTrat > e.TotalTrat {
		return fmt.Errorf("estudo %q: eventos_trat fora de 0..total_trat", e.Nome)
	}
	if e.EventosCtrl < 0 || e.EventosCtrl > e.TotalCtrl {
		return fmt.Errorf("estudo %q: eventos_ctrl fora de 0..total_ctrl", e.Nome)
	}
	return nil
}

// analisarEstudo calcula RR (método log), diferença de risco e NNT.
// Se alguma célula da tabela 2x2 for zero, aplica a correção de
// Haldane–Anscombe (+0,5 em todas as células) só para o RR e seu erro-padrão.
func analisarEstudo(e Estudo) (ResultadoEstudo, error) {
	if err := validarEstudo(e); err != nil {
		return ResultadoEstudo{}, err
	}
	a, n1 := float64(e.EventosTrat), float64(e.TotalTrat)
	c, n0 := float64(e.EventosCtrl), float64(e.TotalCtrl)
	rt, rc := a/n1, c/n0

	aa, nn1, cc, nn0 := a, n1, c, n0
	correcao := a == 0 || c == 0 || a == n1 || c == n0
	if correcao {
		aa, cc = a+0.5, c+0.5
		nn1, nn0 = n1+1, n0+1
	}
	logRR := math.Log((aa / nn1) / (cc / nn0))
	seLog := math.Sqrt(1/aa - 1/nn1 + 1/cc - 1/nn0)

	dr := rt - rc
	seDR := math.Sqrt(rt*(1-rt)/n1 + rc*(1-rc)/n0)

	r := ResultadoEstudo{
		Nome: e.Nome, Estrato: e.Estrato,
		EventosTrat: e.EventosTrat, TotalTrat: e.TotalTrat,
		EventosCtrl: e.EventosCtrl, TotalCtrl: e.TotalCtrl,
		RiscoTrat: rt, RiscoCtrl: rc,
		RR: math.Exp(logRR), LogRR: logRR, SELogRR: seLog,
		RRICInf:   math.Exp(logRR - z95*seLog),
		RRICSup:   math.Exp(logRR + z95*seLog),
		Diferenca: dr,
		DRICInf:   dr - z95*seDR,
		DRICSup:   dr + z95*seDR,
		Correcao:  correcao,
	}
	switch {
	case dr < 0:
		r.Direcao = "beneficio"
		r.NNT = 1 / -dr
	case dr > 0:
		r.Direcao = "dano"
		r.NNT = 1 / dr
	default:
		r.Direcao = "nulo"
	}
	return r, nil
}

// pBilateral devolve o p bilateral de um z pela função erro complementar.
func pBilateral(z float64) float64 {
	return math.Erfc(math.Abs(z) / math.Sqrt2)
}

func combinar(logs, ses []float64, tau2 float64) Combinado {
	var sw, swy float64
	for i := range logs {
		w := 1 / (ses[i]*ses[i] + tau2)
		sw += w
		swy += w * logs[i]
	}
	media := swy / sw
	se := math.Sqrt(1 / sw)
	z := media / se
	return Combinado{
		RR: math.Exp(media), SE: se, Z: z, P: pBilateral(z),
		ICInf: math.Exp(media - z95*se),
		ICSup: math.Exp(media + z95*se),
	}
}

// heterogeneidade devolve Q de Cochran, I² (%) e tau² de DerSimonian–Laird.
func heterogeneidade(logs, ses []float64) (q float64, i2, tau2 float64) {
	k := len(logs)
	if k < 2 {
		return 0, 0, 0
	}
	var sw, swy, sw2 float64
	ws := make([]float64, k)
	for i := range logs {
		ws[i] = 1 / (ses[i] * ses[i])
		sw += ws[i]
		swy += ws[i] * logs[i]
		sw2 += ws[i] * ws[i]
	}
	media := swy / sw
	for i := range logs {
		d := logs[i] - media
		q += ws[i] * d * d
	}
	gl := float64(k - 1)
	if q > gl {
		i2 = (q - gl) / q * 100
		tau2 = (q - gl) / (sw - sw2/sw)
	}
	return q, i2, tau2
}

// Sintetizar roda a metanálise completa: efeito fixo (variância inversa),
// efeito aleatório (DerSimonian–Laird), heterogeneidade, diferença de risco
// combinada/NNT e, havendo estratos, a síntese por estrato.
func Sintetizar(estudos []Estudo) (Sintese, error) {
	if len(estudos) == 0 {
		return Sintese{}, fmt.Errorf("nenhum estudo fornecido")
	}
	s := Sintese{Aviso: avisoHonesto, NEstudos: len(estudos)}
	logs := make([]float64, len(estudos))
	ses := make([]float64, len(estudos))
	for i, e := range estudos {
		r, err := analisarEstudo(e)
		if err != nil {
			return Sintese{}, err
		}
		s.Estudos = append(s.Estudos, r)
		logs[i], ses[i] = r.LogRR, r.SELogRR
		s.TotalTrat += e.TotalTrat
		s.TotalCtrl += e.TotalCtrl
		s.EventosTrat += e.EventosTrat
		s.EventosCtrl += e.EventosCtrl
	}
	s.Q, s.I2, s.Tau2 = heterogeneidade(logs, ses)
	s.GL = len(estudos) - 1
	s.Fixo = combinar(logs, ses, 0)
	s.Aleatorio = combinar(logs, ses, s.Tau2)

	// Pesos percentuais de cada estudo nos dois modelos.
	var swF, swA float64
	for _, se := range ses {
		swF += 1 / (se * se)
		swA += 1 / (se*se + s.Tau2)
	}
	for i, se := range ses {
		s.Estudos[i].PesoFixo = 100 / (se * se) / swF
		s.Estudos[i].PesoAleat = 100 / (se*se + s.Tau2) / swA
	}

	// Diferença de risco combinada (efeito fixo, variância inversa).
	var sw, swy float64
	for _, r := range s.Estudos {
		se := (r.DRICSup - r.DRICInf) / (2 * z95)
		if se == 0 {
			continue
		}
		w := 1 / (se * se)
		sw += w
		swy += w * r.Diferenca
	}
	if sw > 0 {
		s.DRCombinada = swy / sw
		se := math.Sqrt(1 / sw)
		s.DRICInf = s.DRCombinada - z95*se
		s.DRICSup = s.DRCombinada + z95*se
		if s.DRCombinada != 0 {
			s.NNTCombinado = 1 / math.Abs(s.DRCombinada)
		}
	}

	// Estratos (ordem alfabética, determinística).
	porEstrato := map[string][]int{}
	for i, e := range estudos {
		if e.Estrato != "" {
			porEstrato[e.Estrato] = append(porEstrato[e.Estrato], i)
		}
	}
	nomes := make([]string, 0, len(porEstrato))
	for n := range porEstrato {
		nomes = append(nomes, n)
	}
	sort.Strings(nomes)
	for _, nome := range nomes {
		idx := porEstrato[nome]
		lg := make([]float64, len(idx))
		se := make([]float64, len(idx))
		for j, i := range idx {
			lg[j], se[j] = logs[i], ses[i]
		}
		_, i2, tau2 := heterogeneidade(lg, se)
		s.Estratos = append(s.Estratos, SinteseEstrato{
			Estrato: nome, NEstudos: len(idx),
			Fixo: combinar(lg, se, 0), Aleatorio: combinar(lg, se, tau2), I2: i2,
		})
	}
	return s, nil
}

// LerCSV lê estudos de um CSV com cabeçalho:
// nome,eventos_trat,total_trat,eventos_ctrl,total_ctrl[,estrato]
// Linhas começando com # são comentários.
func LerCSV(r io.Reader) ([]Estudo, error) {
	bruto, err := io.ReadAll(io.LimitReader(r, 1<<20))
	if err != nil {
		return nil, err
	}
	var linhas []string
	for _, l := range strings.Split(string(bruto), "\n") {
		if strings.HasPrefix(strings.TrimSpace(l), "#") {
			continue
		}
		linhas = append(linhas, l)
	}
	leitor := csv.NewReader(strings.NewReader(strings.Join(linhas, "\n")))
	leitor.TrimLeadingSpace = true
	registros, err := leitor.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("CSV inválido: %w", err)
	}
	if len(registros) < 2 {
		return nil, fmt.Errorf("CSV precisa de cabeçalho e ao menos um estudo")
	}
	cab := registros[0]
	esperado := []string{"nome", "eventos_trat", "total_trat", "eventos_ctrl", "total_ctrl"}
	if len(cab) < len(esperado) {
		return nil, fmt.Errorf("cabeçalho esperado: %s[,estrato]", strings.Join(esperado, ","))
	}
	for i, e := range esperado {
		if strings.ToLower(strings.TrimSpace(cab[i])) != e {
			return nil, fmt.Errorf("coluna %d: esperado %q, veio %q", i+1, e, cab[i])
		}
	}
	var estudos []Estudo
	for n, reg := range registros[1:] {
		if len(reg) == 1 && strings.TrimSpace(reg[0]) == "" {
			continue
		}
		if len(reg) < 5 {
			return nil, fmt.Errorf("linha %d: faltam colunas", n+2)
		}
		nums := make([]int, 4)
		for i := 0; i < 4; i++ {
			v, err := strconv.Atoi(strings.TrimSpace(reg[i+1]))
			if err != nil {
				return nil, fmt.Errorf("linha %d, coluna %d: %q não é inteiro", n+2, i+2, reg[i+1])
			}
			nums[i] = v
		}
		e := Estudo{
			Nome:        strings.TrimSpace(reg[0]),
			EventosTrat: nums[0], TotalTrat: nums[1],
			EventosCtrl: nums[2], TotalCtrl: nums[3],
		}
		if len(reg) >= 6 {
			e.Estrato = strings.TrimSpace(reg[5])
		}
		if err := validarEstudo(e); err != nil {
			return nil, fmt.Errorf("linha %d: %w", n+2, err)
		}
		estudos = append(estudos, e)
	}
	if len(estudos) == 0 {
		return nil, fmt.Errorf("nenhum estudo no CSV")
	}
	return estudos, nil
}
