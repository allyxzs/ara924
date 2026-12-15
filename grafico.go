package main

import (
	"fmt"
	"math"
	"strings"
)

// graficoSVG desenha o forest plot da demo: um ponto por estudo (tamanho ∝
// peso no modelo aleatório), bigodes = IC 95%, losango = efeito combinado
// aleatório (DerSimonian–Laird). Escala logarítmica de 0,25 a 4.
// Determinístico byte a byte: sem datas, sem aleatoriedade.
func graficoSVG() string {
	s, err := Sintetizar(estudosDemo())
	if err != nil {
		return "<svg xmlns=\"http://www.w3.org/2000/svg\"/>"
	}
	const (
		larg   = 920
		margE  = 210 // rótulos dos estudos
		margD  = 250 // valores numéricos
		topo   = 108
		linhaH = 44
	)
	plotW := float64(larg - margE - margD)
	alt := topo + linhaH*(len(s.Estudos)+2) + 56
	// escala log: x(rr) mapeia [log 0.25, log 4] -> [margE, margE+plotW]
	x := func(rr float64) float64 {
		lo, hi := math.Log(0.25), math.Log(4)
		v := (math.Log(rr) - lo) / (hi - lo)
		if v < 0 {
			v = 0
		}
		if v > 1 {
			v = 1
		}
		return float64(margE) + v*plotW
	}

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", larg, alt, larg, alt)
	b.WriteString(`<rect width="100%" height="100%" fill="#f4f1e6"/>` + "\n")
	b.WriteString(`<text x="28" y="40" font-family="Georgia,serif" font-size="24" fill="#173f3a">ARA 924 — Saúde de Precisão · forest plot</text>` + "\n")
	b.WriteString(`<text x="28" y="64" font-family="monospace" font-size="13" fill="#7a2e22">ESTUDOS FICTÍCIOS/SINTÉTICOS DE DEMONSTRAÇÃO — sem diagnóstico nem recomendação médica</text>` + "\n")
	fmt.Fprintf(&b, `<text x="%d" y="90" font-family="monospace" font-size="12" fill="#43514d">estudo</text>`+"\n", 28)
	fmt.Fprintf(&b, `<text x="%d" y="90" font-family="monospace" font-size="12" fill="#43514d">RR (IC 95%%) · peso</text>`+"\n", larg-margD+18)

	// grade vertical + linha do nulo (RR=1)
	gradeY2 := topo + linhaH*(len(s.Estudos)+1)
	for _, rr := range []float64{0.25, 0.5, 1, 2, 4} {
		cor, largura := "#d8d2bd", 1
		if rr == 1 {
			cor, largura = "#7a2e22", 2
		}
		fmt.Fprintf(&b, `<line x1="%.1f" y1="%d" x2="%.1f" y2="%d" stroke="%s" stroke-width="%d"/>`+"\n",
			x(rr), topo-14, x(rr), gradeY2, cor, largura)
		fmt.Fprintf(&b, `<text x="%.1f" y="%d" text-anchor="middle" font-family="monospace" font-size="12" fill="#43514d">%g</text>`+"\n",
			x(rr), gradeY2+22, rr)
	}
	fmt.Fprintf(&b, `<text x="%.1f" y="%d" text-anchor="middle" font-family="monospace" font-size="11" fill="#43514d">← menos eventos na intervenção · risco relativo (escala log) · mais eventos →</text>`+"\n",
		float64(margE)+plotW/2, gradeY2+42)

	for i, e := range s.Estudos {
		cy := topo + i*linhaH + linhaH/2
		cor := "#1d7a6f"
		if e.Estrato == "marcador-" {
			cor = "#b07d2b"
		}
		fmt.Fprintf(&b, `<text x="28" y="%d" font-family="monospace" font-size="14" fill="#173f3a">%s</text>`+"\n", cy+5, e.Nome)
		fmt.Fprintf(&b, `<text x="112" y="%d" font-family="monospace" font-size="12" fill="#43514d">%s %d/%d × %d/%d</text>`+"\n",
			cy+5, e.Estrato, e.EventosTrat, e.TotalTrat, e.EventosCtrl, e.TotalCtrl)
		// bigodes do IC
		fmt.Fprintf(&b, `<line x1="%.1f" y1="%d" x2="%.1f" y2="%d" stroke="%s" stroke-width="2.5"/>`+"\n",
			x(e.RRICInf), cy, x(e.RRICSup), cy, cor)
		for _, ponta := range []float64{e.RRICInf, e.RRICSup} {
			fmt.Fprintf(&b, `<line x1="%.1f" y1="%d" x2="%.1f" y2="%d" stroke="%s" stroke-width="2.5"/>`+"\n",
				x(ponta), cy-7, x(ponta), cy+7, cor)
		}
		// quadrado proporcional ao peso aleatório
		lado := 7 + e.PesoAleat*0.55
		fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s"/>`+"\n",
			x(e.RR)-lado/2, float64(cy)-lado/2, lado, lado, cor)
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="monospace" font-size="13" fill="#173f3a">%.2f (%.2f–%.2f) · %.1f%%</text>`+"\n",
			larg-margD+18, cy+5, e.RR, e.RRICInf, e.RRICSup, e.PesoAleat)
	}

	// losango do combinado aleatório
	cy := topo + len(s.Estudos)*linhaH + linhaH/2
	fmt.Fprintf(&b, `<line x1="28" y1="%d" x2="%d" y2="%d" stroke="#d8d2bd"/>`+"\n", cy-linhaH/2, larg-28, cy-linhaH/2)
	fmt.Fprintf(&b, `<text x="28" y="%d" font-family="monospace" font-size="14" font-weight="bold" fill="#173f3a">Combinado (DL)</text>`+"\n", cy+5)
	fmt.Fprintf(&b, `<polygon points="%.1f,%d %.1f,%d %.1f,%d %.1f,%d" fill="#173f3a"/>`+"\n",
		x(s.Aleatorio.ICInf), cy, x(s.Aleatorio.RR), cy-13, x(s.Aleatorio.ICSup), cy, x(s.Aleatorio.RR), cy+13)
	fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="monospace" font-size="13" font-weight="bold" fill="#173f3a">%.2f (%.2f–%.2f)</text>`+"\n",
		larg-margD+18, cy+5, s.Aleatorio.RR, s.Aleatorio.ICInf, s.Aleatorio.ICSup)
	fmt.Fprintf(&b, `<text x="28" y="%d" font-family="monospace" font-size="12" fill="#43514d">Heterogeneidade: Q=%.2f (gl=%d) · I²=%.1f%% · tau²=%.4f · NNT combinado ≈ %.1f</text>`+"\n",
		alt-16, s.Q, s.GL, s.I2, s.Tau2, s.NNTCombinado)
	b.WriteString("</svg>\n")
	return b.String()
}
