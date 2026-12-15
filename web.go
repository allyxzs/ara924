package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

func escreverJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

func novoMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			escreverJSON(w, http.StatusNotFound, map[string]string{"erro": "rota não encontrada"})
			return
		}
		if r.Method != http.MethodGet {
			escreverJSON(w, http.StatusMethodNotAllowed, map[string]string{"erro": "use GET"})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		io.WriteString(w, paginaHTML())
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			escreverJSON(w, http.StatusMethodNotAllowed, map[string]string{"erro": "use GET"})
			return
		}
		escreverJSON(w, http.StatusOK, map[string]string{
			"status": "ok", "agente": "ara924", "nome": "Saúde de Precisão", "versao": versao,
		})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			escreverJSON(w, http.StatusMethodNotAllowed, map[string]string{"erro": "use GET"})
			return
		}
		s, err := Sintetizar(estudosDemo())
		if err != nil {
			escreverJSON(w, http.StatusInternalServerError, map[string]string{"erro": err.Error()})
			return
		}
		escreverJSON(w, http.StatusOK, s)
	})
	mux.HandleFunc("/api/analisar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			escreverJSON(w, http.StatusMethodNotAllowed, map[string]string{"erro": "use POST"})
			return
		}
		corpo, err := io.ReadAll(io.LimitReader(r.Body, 256<<10))
		if err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": "corpo ilegível"})
			return
		}
		var entrada struct {
			CSV     string   `json:"csv"`
			Estudos []Estudo `json:"estudos"`
		}
		if err := json.Unmarshal(corpo, &entrada); err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]string{
				"erro": `JSON inválido; envie {"csv":"..."} ou {"estudos":[...]}`})
			return
		}
		estudos := entrada.Estudos
		if strings.TrimSpace(entrada.CSV) != "" {
			estudos, err = LerCSV(strings.NewReader(entrada.CSV))
			if err != nil {
				escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": err.Error()})
				return
			}
		}
		s, err := Sintetizar(estudos)
		if err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": err.Error()})
			return
		}
		escreverJSON(w, http.StatusOK, s)
	})
	return mux
}

func servir(porta int) error {
	endereco := fmt.Sprintf("127.0.0.1:%d", porta)
	fmt.Printf("ARA 924 — Saúde de Precisão em http://%s (só local, Ctrl+C para parar)\n", endereco)
	return http.ListenAndServe(endereco, novoMux())
}
