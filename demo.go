package main

import (
	"fmt"
	"strings"
)

// estudosDemo são FICTÍCIOS/SINTÉTICOS, inventados para demonstração:
// um "Composto Alfa" imaginário contra placebo, desfecho imaginário,
// estratificado por um marcador imaginário. Não são dados reais.
func estudosDemo() []Estudo {
	return []Estudo{
		{Nome: "Alfa-01", EventosTrat: 18, TotalTrat: 120, EventosCtrl: 30, TotalCtrl: 118, Estrato: "marcador+"},
		{Nome: "Alfa-02", EventosTrat: 25, TotalTrat: 200, EventosCtrl: 41, TotalCtrl: 195, Estrato: "marcador+"},
		{Nome: "Alfa-03", EventosTrat: 8, TotalTrat: 90, EventosCtrl: 19, TotalCtrl: 88, Estrato: "marcador+"},
		{Nome: "Beta-01", EventosTrat: 34, TotalTrat: 180, EventosCtrl: 38, TotalCtrl: 175, Estrato: "marcador-"},
		{Nome: "Beta-02", EventosTrat: 28, TotalTrat: 150, EventosCtrl: 30, TotalCtrl: 148, Estrato: "marcador-"},
		{Nome: "Beta-03", EventosTrat: 22, TotalTrat: 110, EventosCtrl: 17, TotalCtrl: 112, Estrato: "marcador-"},
	}
}

func formatarSintese(s Sintese) string {
	var b strings.Builder
	b.WriteString("ARA 924 — Saúde de Precisão · síntese de evidências (metanálise local)\n")
	b.WriteString("Estudos FICTÍCIOS/SINTÉTICOS de demonstração — não são dados reais.\n")
	b.WriteString("Sem diagnóstico nem recomendação médica: só estatística sobre os números fornecidos.\n\n")
	fmt.Fprintf(&b, "%-9s %-10s %12s %12s %22s %9s %7s\n",
		"estudo", "estrato", "intervenção", "controle", "RR (IC 95%)", "dif.risco", "NNT")
	for _, e := range s.Estudos {
		fmt.Fprintf(&b, "%-9s %-10s %5d/%-6d %5d/%-6d %6.2f (%4.2f–%4.2f)   %+8.3f %7.1f\n",
			e.Nome, e.Estrato, e.EventosTrat, e.TotalTrat, e.EventosCtrl, e.TotalCtrl,
			e.RR, e.RRICInf, e.RRICSup, e.Diferenca, e.NNT)
	}
	fmt.Fprintf(&b, "\nParticipantes: %d (intervenção %d, controle %d) · eventos %d × %d\n",
		s.TotalTrat+s.TotalCtrl, s.TotalTrat, s.TotalCtrl, s.EventosTrat, s.EventosCtrl)
	fmt.Fprintf(&b, "Efeito fixo (variância inversa):      RR %.2f (IC 95%% %.2f–%.2f), z=%.2f, p=%.4f\n",
		s.Fixo.RR, s.Fixo.ICInf, s.Fixo.ICSup, s.Fixo.Z, s.Fixo.P)
	fmt.Fprintf(&b, "Efeito aleatório (DerSimonian–Laird): RR %.2f (IC 95%% %.2f–%.2f), z=%.2f, p=%.4f\n",
		s.Aleatorio.RR, s.Aleatorio.ICInf, s.Aleatorio.ICSup, s.Aleatorio.Z, s.Aleatorio.P)
	fmt.Fprintf(&b, "Heterogeneidade: Q de Cochran = %.2f (gl=%d), I² = %.1f%%, tau² = %.4f\n",
		s.Q, s.GL, s.I2, s.Tau2)
	fmt.Fprintf(&b, "Diferença de risco combinada: %+.3f (IC 95%% %+.3f a %+.3f) → NNT combinado ≈ %.1f\n",
		s.DRCombinada, s.DRICInf, s.DRICSup, s.NNTCombinado)
	if len(s.Estratos) > 0 {
		b.WriteString("\nPor estrato (efeito aleatório DL):\n")
		for _, e := range s.Estratos {
			fmt.Fprintf(&b, "  %-10s %d estudos · RR %.2f (IC 95%% %.2f–%.2f) · I² = %.1f%%\n",
				e.Estrato, e.NEstudos, e.Aleatorio.RR, e.Aleatorio.ICInf, e.Aleatorio.ICSup, e.I2)
		}
	}
	b.WriteString("\nLeitura honesta: RR < 1 indica menos eventos no grupo intervenção\n")
	b.WriteString("nestes números fictícios. Isso não é evidência sobre nenhum tratamento real.\n")
	return b.String()
}

func rodarDemo() string {
	s, err := Sintetizar(estudosDemo())
	if err != nil {
		return "erro na demo: " + err.Error() + "\n"
	}
	return formatarSintese(s)
}
