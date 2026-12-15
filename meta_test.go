package main

import (
	"bytes"
	"math"
	"os"
	"strings"
	"testing"
)

func perto(t *testing.T, nome string, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s: got %.6f, want %.6f (±%g)", nome, got, want, tol)
	}
}

func TestEstudoUnicoRRConhecido(t *testing.T) {
	r, err := analisarEstudo(Estudo{Nome: "x", EventosTrat: 10, TotalTrat: 100, EventosCtrl: 20, TotalCtrl: 100})
	if err != nil {
		t.Fatal(err)
	}
	perto(t, "RR", r.RR, 0.5, 1e-9)
	perto(t, "SE log", r.SELogRR, math.Sqrt(0.13), 1e-9)
	perto(t, "IC inf", r.RRICInf, 0.2466, 0.001)
	perto(t, "IC sup", r.RRICSup, 1.0138, 0.001)
	perto(t, "dif risco", r.Diferenca, -0.1, 1e-9)
	perto(t, "NNT", r.NNT, 10, 1e-9)
	if r.Direcao != "beneficio" || r.Correcao {
		t.Errorf("direcao/correcao inesperadas: %s %v", r.Direcao, r.Correcao)
	}
}

func TestCelulaZeroCorrecao(t *testing.T) {
	r, err := analisarEstudo(Estudo{Nome: "z", EventosTrat: 0, TotalTrat: 50, EventosCtrl: 5, TotalCtrl: 50})
	if err != nil {
		t.Fatal(err)
	}
	if !r.Correcao {
		t.Error("esperava correção de Haldane–Anscombe")
	}
	// (0,5/51)/(5,5/51) = 1/11
	perto(t, "RR corrigido", r.RR, 1.0/11.0, 1e-9)
	if !(r.RRICInf < r.RR && r.RR < r.RRICSup) {
		t.Errorf("IC não contém o RR: %.3f %.3f %.3f", r.RRICInf, r.RR, r.RRICSup)
	}
}

func TestValidacao(t *testing.T) {
	casos := []Estudo{
		{Nome: "", EventosTrat: 1, TotalTrat: 10, EventosCtrl: 1, TotalCtrl: 10},
		{Nome: "a", EventosTrat: 11, TotalTrat: 10, EventosCtrl: 1, TotalCtrl: 10},
		{Nome: "a", EventosTrat: 1, TotalTrat: 0, EventosCtrl: 1, TotalCtrl: 10},
		{Nome: "a", EventosTrat: -1, TotalTrat: 10, EventosCtrl: 1, TotalCtrl: 10},
	}
	for _, c := range casos {
		if _, err := analisarEstudo(c); err == nil {
			t.Errorf("esperava erro para %+v", c)
		}
	}
	if _, err := Sintetizar(nil); err == nil {
		t.Error("síntese vazia deveria falhar")
	}
}

func TestMetaEstudosIdenticos(t *testing.T) {
	e := Estudo{Nome: "a", EventosTrat: 10, TotalTrat: 100, EventosCtrl: 20, TotalCtrl: 100}
	e2 := e
	e2.Nome = "b"
	s, err := Sintetizar([]Estudo{e, e2})
	if err != nil {
		t.Fatal(err)
	}
	perto(t, "RR fixo", s.Fixo.RR, 0.5, 1e-9)
	perto(t, "RR aleatório", s.Aleatorio.RR, 0.5, 1e-9)
	perto(t, "Q", s.Q, 0, 1e-9)
	perto(t, "I2", s.I2, 0, 1e-9)
	perto(t, "tau2", s.Tau2, 0, 1e-12)
	// IC combinado mais estreito que o de um estudo só
	um, _ := analisarEstudo(e)
	if !(s.Fixo.ICSup-s.Fixo.ICInf < um.RRICSup-um.RRICInf) {
		t.Error("IC combinado deveria ser mais estreito")
	}
	perto(t, "pesos somam 100", s.Estudos[0].PesoAleat+s.Estudos[1].PesoAleat, 100, 1e-9)
}

func TestHeterogeneidadeAlta(t *testing.T) {
	s, err := Sintetizar([]Estudo{
		{Nome: "a", EventosTrat: 5, TotalTrat: 200, EventosCtrl: 40, TotalCtrl: 200},
		{Nome: "b", EventosTrat: 40, TotalTrat: 200, EventosCtrl: 5, TotalCtrl: 200},
	})
	if err != nil {
		t.Fatal(err)
	}
	if s.I2 < 90 {
		t.Errorf("I² deveria ser alto, veio %.1f", s.I2)
	}
	if s.Tau2 <= 0 {
		t.Errorf("tau² deveria ser positivo, veio %g", s.Tau2)
	}
	perto(t, "RR combinado ~1", s.Aleatorio.RR, 1, 0.01)
	// modelo aleatório mais incerto que o fixo sob heterogeneidade
	if !(s.Aleatorio.SE > s.Fixo.SE) {
		t.Error("SE aleatório deveria superar o fixo")
	}
}

func TestDemoValores(t *testing.T) {
	s, err := Sintetizar(estudosDemo())
	if err != nil {
		t.Fatal(err)
	}
	if s.NEstudos != 6 || s.TotalTrat != 850 || s.TotalCtrl != 836 {
		t.Errorf("totais inesperados: %d estudos, %d/%d", s.NEstudos, s.TotalTrat, s.TotalCtrl)
	}
	if !(s.Aleatorio.RR > 0.6 && s.Aleatorio.RR < 0.85) {
		t.Errorf("RR combinado fora do esperado: %.3f", s.Aleatorio.RR)
	}
	if len(s.Estratos) != 2 {
		t.Fatalf("esperava 2 estratos, veio %d", len(s.Estratos))
	}
	// marcador+ (Alfa) tem efeito maior que marcador- (Beta) nos dados fictícios
	var mais, menos float64
	for _, e := range s.Estratos {
		if e.Estrato == "marcador+" {
			mais = e.Aleatorio.RR
		} else {
			menos = e.Aleatorio.RR
		}
	}
	if !(mais < menos) {
		t.Errorf("estrato marcador+ deveria ter RR menor: %.3f × %.3f", mais, menos)
	}
	if s.NNTCombinado <= 0 {
		t.Error("NNT combinado deveria ser positivo")
	}
	d1, d2 := rodarDemo(), rodarDemo()
	if d1 != d2 {
		t.Error("demo não é determinística")
	}
	for _, trecho := range []string{"FICTÍCIOS", "Sem diagnóstico", "DerSimonian", "I²"} {
		if !strings.Contains(d1, trecho) {
			t.Errorf("demo sem %q", trecho)
		}
	}
}

func TestCSVExemplo(t *testing.T) {
	f, err := os.Open("exemplo/estudos.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	estudos, err := LerCSV(f)
	if err != nil {
		t.Fatal(err)
	}
	if len(estudos) != 6 || estudos[0].Nome != "Alfa-01" || estudos[0].Estrato != "marcador+" {
		t.Errorf("CSV do exemplo inesperado: %+v", estudos)
	}
	// exemplo e demo são os mesmos números
	demo := estudosDemo()
	for i := range demo {
		if estudos[i] != demo[i] {
			t.Errorf("linha %d difere da demo: %+v × %+v", i, estudos[i], demo[i])
		}
	}
}

func TestCSVMalformado(t *testing.T) {
	for _, csv := range []string{
		"a,b,c\n1,2,3\n",
		"nome,eventos_trat,total_trat,eventos_ctrl,total_ctrl\nx,dez,10,1,10\n",
		"nome,eventos_trat,total_trat,eventos_ctrl,total_ctrl\nx,20,10,1,10\n",
		"nome,eventos_trat,total_trat,eventos_ctrl,total_ctrl\n",
	} {
		if _, err := LerCSV(strings.NewReader(csv)); err == nil {
			t.Errorf("esperava erro para CSV %q", csv)
		}
	}
}

func TestGraficoDeterministico(t *testing.T) {
	g1, g2 := graficoSVG(), graficoSVG()
	if g1 != g2 {
		t.Error("grafico não é determinístico")
	}
	for _, trecho := range []string{"<svg", "forest plot", "Combinado (DL)", "FICTÍCIOS", "Alfa-01", "Beta-03"} {
		if !strings.Contains(g1, trecho) {
			t.Errorf("grafico sem %q", trecho)
		}
	}
}

func TestCLIAnalisarEEstudo(t *testing.T) {
	var buf bytes.Buffer
	if err := comandoAnalisar([]string{"exemplo/estudos.csv"}, &buf); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "Efeito aleatório") {
		t.Errorf("saída inesperada:\n%s", buf.String())
	}
	buf.Reset()
	if err := comandoAnalisar([]string{"--json", "exemplo/estudos.csv"}, &buf); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), `"efeito_aleatorio_dl"`) {
		t.Errorf("JSON inesperado:\n%s", buf.String())
	}
	buf.Reset()
	if err := comandoEstudo([]string{"10", "100", "20", "100"}, &buf); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "Risco relativo: 0.50") || !strings.Contains(buf.String(), "NNT (beneficio): 10.0") {
		t.Errorf("estudo único inesperado:\n%s", buf.String())
	}
	if err := comandoEstudo([]string{"1", "2"}, &buf); err == nil {
		t.Error("estudo com argumentos faltando deveria falhar")
	}
}
