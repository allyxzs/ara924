package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
)

const versao = "1.0.0"

const ajuda = `ARA 924 — Saúde de Precisão
Bancada de laboratório clínico: síntese de evidências (metanálise) 100% local.

Uso:
  ara924 demo                        síntese dos estudos fictícios de demonstração
  ara924 analisar <estudos.csv>      metanálise de um CSV de estudos 2x2
                                     (nome,eventos_trat,total_trat,eventos_ctrl,total_ctrl[,estrato])
  ara924 analisar --json <arq.csv>   idem, saída em JSON
  ara924 estudo <a> <n1> <c> <n0>    um estudo único: a eventos em n1 (intervenção)
                                     contra c eventos em n0 (controle)
  ara924 serve [porta]               bancada web em http://127.0.0.1:9240 (só local)
  ara924 grafico [arquivo]           forest plot SVG da demo (padrão: assets/grafico.svg)
  ara924 versao                      mostra a versão
  ara924 help                        esta ajuda

Honestidade: os estudos da demo são fictícios/sintéticos. A ferramenta só faz
estatística sobre números fornecidos — sem diagnóstico, sem recomendação
médica, sem rede externa. Nada sai da sua máquina.
`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		io.WriteString(os.Stdout, ajuda)
		return
	}
	erro := func(err error) {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
	switch args[0] {
	case "help", "-h", "--help", "ajuda":
		io.WriteString(os.Stdout, ajuda)
	case "versao", "--version", "-v":
		fmt.Printf("ARA 924 Saúde de Precisão %s\n", versao)
	case "demo":
		fmt.Print(rodarDemo())
	case "analisar", "analise":
		if err := comandoAnalisar(args[1:], os.Stdout); err != nil {
			erro(err)
		}
	case "estudo":
		if err := comandoEstudo(args[1:], os.Stdout); err != nil {
			erro(err)
		}
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(graficoSVG()), 0o644); err != nil {
			erro(err)
		}
		fmt.Printf("forest plot gravado em %s\n", destino)
	case "serve", "servir":
		porta := 9240
		if len(args) > 1 {
			p, err := strconv.Atoi(args[1])
			if err != nil || p < 1 || p > 65535 {
				fmt.Fprintln(os.Stderr, "erro: porta inválida:", args[1])
				os.Exit(2)
			}
			porta = p
		}
		if err := servir(porta); err != nil {
			erro(err)
		}
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n\n%s", args[0], ajuda)
		os.Exit(2)
	}
}

func comandoAnalisar(args []string, saida io.Writer) error {
	jsonSaida := false
	var arquivo string
	for _, a := range args {
		if a == "--json" {
			jsonSaida = true
		} else {
			arquivo = a
		}
	}
	if arquivo == "" {
		return fmt.Errorf("uso: ara924 analisar [--json] <estudos.csv>  (ex.: exemplo/estudos.csv)")
	}
	f, err := os.Open(arquivo)
	if err != nil {
		return err
	}
	defer f.Close()
	estudos, err := LerCSV(f)
	if err != nil {
		return err
	}
	s, err := Sintetizar(estudos)
	if err != nil {
		return err
	}
	if jsonSaida {
		enc := json.NewEncoder(saida)
		enc.SetIndent("", "  ")
		return enc.Encode(s)
	}
	_, err = io.WriteString(saida, formatarSintese(s))
	return err
}

func comandoEstudo(args []string, saida io.Writer) error {
	if len(args) != 4 {
		return fmt.Errorf("uso: ara924 estudo <eventos_trat> <total_trat> <eventos_ctrl> <total_ctrl>")
	}
	nums := make([]int, 4)
	for i, a := range args {
		v, err := strconv.Atoi(a)
		if err != nil {
			return fmt.Errorf("%q não é inteiro", a)
		}
		nums[i] = v
	}
	r, err := analisarEstudo(Estudo{
		Nome: "estudo único", EventosTrat: nums[0], TotalTrat: nums[1],
		EventosCtrl: nums[2], TotalCtrl: nums[3],
	})
	if err != nil {
		return err
	}
	fmt.Fprintf(saida, "Estudo único 2x2: %d/%d (risco %.3f) × %d/%d (risco %.3f)\n",
		r.EventosTrat, r.TotalTrat, r.RiscoTrat, r.EventosCtrl, r.TotalCtrl, r.RiscoCtrl)
	fmt.Fprintf(saida, "Risco relativo: %.2f (IC 95%% %.2f–%.2f, método log)\n", r.RR, r.RRICInf, r.RRICSup)
	fmt.Fprintf(saida, "Diferença de risco: %+.3f (IC 95%% %+.3f a %+.3f)\n", r.Diferenca, r.DRICInf, r.DRICSup)
	if r.NNT > 0 {
		fmt.Fprintf(saida, "NNT (%s): %.1f\n", r.Direcao, r.NNT)
	}
	if r.Correcao {
		fmt.Fprintln(saida, "Nota: célula zero — correção de Haldane–Anscombe (+0,5) aplicada ao RR.")
	}
	fmt.Fprintln(saida, "Sem diagnóstico nem recomendação médica: só estatística sobre os números fornecidos.")
	return nil
}
