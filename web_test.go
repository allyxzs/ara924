package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func pedir(t *testing.T, metodo, rota, corpo string) *httptest.ResponseRecorder {
	t.Helper()
	var leitor *strings.Reader
	if corpo != "" {
		leitor = strings.NewReader(corpo)
	} else {
		leitor = strings.NewReader("")
	}
	req := httptest.NewRequest(metodo, rota, leitor)
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, req)
	return rec
}

func TestHealth(t *testing.T) {
	rec := pedir(t, http.MethodGet, "/api/health", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	var v map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatal(err)
	}
	if v["status"] != "ok" || v["agente"] != "ara924" {
		t.Errorf("health inesperado: %v", v)
	}
}

func TestPaginaBancada(t *testing.T) {
	rec := pedir(t, http.MethodGet, "/", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	corpo := rec.Body.String()
	for _, trecho := range []string{"bancada de laboratório", "tubos", "Prontuário",
		"SEM DIAGNÓSTICO", "forest plot", "/api/analisar", "marcador+"} {
		if !strings.Contains(corpo, trecho) {
			t.Errorf("página sem %q", trecho)
		}
	}
}

func TestAPIDemo(t *testing.T) {
	rec := pedir(t, http.MethodGet, "/api/demo", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	var s Sintese
	if err := json.Unmarshal(rec.Body.Bytes(), &s); err != nil {
		t.Fatal(err)
	}
	if s.NEstudos != 6 || len(s.Estratos) != 2 || s.Aleatorio.RR <= 0 {
		t.Errorf("demo da API inesperada: %+v", s)
	}
	if !strings.Contains(s.Aviso, "Não faz diagnóstico") {
		t.Errorf("aviso ausente: %q", s.Aviso)
	}
}

func TestAPIAnalisarCSV(t *testing.T) {
	corpo := `{"csv":"nome,eventos_trat,total_trat,eventos_ctrl,total_ctrl\nx,10,100,20,100\ny,5,50,10,50\n"}`
	rec := pedir(t, http.MethodPost, "/api/analisar", corpo)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	var s Sintese
	if err := json.Unmarshal(rec.Body.Bytes(), &s); err != nil {
		t.Fatal(err)
	}
	perto(t, "RR combinado", s.Aleatorio.RR, 0.5, 1e-9)
}

func TestAPIAnalisarEstudosJSON(t *testing.T) {
	corpo := `{"estudos":[{"nome":"x","eventos_trat":10,"total_trat":100,"eventos_ctrl":20,"total_ctrl":100}]}`
	rec := pedir(t, http.MethodPost, "/api/analisar", corpo)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	var s Sintese
	if err := json.Unmarshal(rec.Body.Bytes(), &s); err != nil {
		t.Fatal(err)
	}
	perto(t, "RR", s.Fixo.RR, 0.5, 1e-9)
}

func TestAPIErros(t *testing.T) {
	if rec := pedir(t, http.MethodPost, "/api/analisar", `{"csv":"lixo"}`); rec.Code != http.StatusBadRequest {
		t.Errorf("CSV inválido: status %d", rec.Code)
	}
	if rec := pedir(t, http.MethodPost, "/api/analisar", `{}`); rec.Code != http.StatusBadRequest {
		t.Errorf("sem estudos: status %d", rec.Code)
	}
	if rec := pedir(t, http.MethodGet, "/api/analisar", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET em analisar: status %d", rec.Code)
	}
	if rec := pedir(t, http.MethodGet, "/nada", ""); rec.Code != http.StatusNotFound {
		t.Errorf("rota inexistente: status %d", rec.Code)
	}
}
