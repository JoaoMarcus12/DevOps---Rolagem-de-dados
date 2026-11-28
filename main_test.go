package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func resetStore() {
	store.Clear()
}

func TestHealthCheck(t *testing.T) {
	resetStore()
	r := setupRouter()
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/health", nil)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("esperado 200, recebido %d", w.Code)
	}
}

func TestParseDiceNotation(t *testing.T) {
	tests := []struct {
		notation string
		count    int
		sides    int
		hasError bool
	}{
		{"2d6", 2, 6, false},
		{"1d20", 1, 20, false},
		{"3d8", 3, 8, false},
		{"1D100", 1, 100, false},
		{"invalid", 0, 0, true},
		{"0d6", 0, 0, true},
		{"2d1", 0, 0, true},
		{"101d6", 0, 0, true},
		{"2d", 0, 0, true},
		{"d6", 0, 0, true},
	}

	for _, tt := range tests {
		count, sides, err := parseDiceNotation(tt.notation)
		if tt.hasError && err == nil {
			t.Errorf("notação '%s': esperado erro, nenhum recebido", tt.notation)
			continue
		}
		if !tt.hasError && err != nil {
			t.Errorf("notação '%s': erro inesperado: %v", tt.notation, err)
			continue
		}
		if !tt.hasError && (count != tt.count || sides != tt.sides) {
			t.Errorf("notação '%s': esperado %dd%d, recebido %dd%d", tt.notation, tt.count, tt.sides, count, sides)
		}
	}
}

func TestRollDiceValidNotation(t *testing.T) {
	resetStore()
	r := setupRouter()

	notations := []string{"1d6", "2d6", "1d20", "3d8", "1d100"}
	for _, notation := range notations {
		body, _ := json.Marshal(map[string]string{"notation": notation})
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/roll", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("notação '%s': esperado 200, recebido %d", notation, w.Code)
			continue
		}

		var result RollResult
		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
			t.Errorf("notação '%s': erro ao decodificar resposta: %v", notation, err)
			continue
		}
		if len(result.Results) == 0 {
			t.Errorf("notação '%s': esperado resultados na resposta", notation)
		}
		if result.Total <= 0 {
			t.Errorf("notação '%s': total deve ser maior que 0, recebido %d", notation, result.Total)
		}
	}
}

func TestRollDiceInvalidNotation(t *testing.T) {
	resetStore()
	r := setupRouter()

	notations := []string{"invalid", "abc", "0d6", "2d1", "101d6"}
	for _, notation := range notations {
		body, _ := json.Marshal(map[string]string{"notation": notation})
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/roll", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("notação '%s': esperado 400, recebido %d", notation, w.Code)
		}
	}
}

func TestRollDiceMissingField(t *testing.T) {
	resetStore()
	r := setupRouter()
	body := bytes.NewBufferString("{}")
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/roll", body)
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("esperado 400, recebido %d", w.Code)
	}
}

func TestGetHistoryEmpty(t *testing.T) {
	resetStore()
	r := setupRouter()
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/history", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("esperado 200, recebido %d", w.Code)
	}

	var rolls []RollResult
	json.Unmarshal(w.Body.Bytes(), &rolls)
	if len(rolls) != 0 {
		t.Errorf("esperado histórico vazio, recebido %d itens", len(rolls))
	}
}

func TestGetHistoryAfterRoll(t *testing.T) {
	resetStore()
	r := setupRouter()

	body, _ := json.Marshal(map[string]string{"notation": "1d6"})
	req, _ := http.NewRequest(http.MethodPost, "/roll", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(httptest.NewRecorder(), req)

	w := httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodGet, "/history", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("esperado 200, recebido %d", w.Code)
	}

	var rolls []RollResult
	json.Unmarshal(w.Body.Bytes(), &rolls)
	if len(rolls) != 1 {
		t.Errorf("esperado 1 rolagem no histórico, recebido %d", len(rolls))
	}
	if rolls[0].Notation != "1d6" {
		t.Errorf("esperado notação '1d6', recebido '%s'", rolls[0].Notation)
	}
}

func TestClearHistory(t *testing.T) {
	resetStore()
	r := setupRouter()

	for i := 0; i < 3; i++ {
		body, _ := json.Marshal(map[string]string{"notation": "2d6"})
		req, _ := http.NewRequest(http.MethodPost, "/roll", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(httptest.NewRecorder(), req)
	}

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodDelete, "/history", nil)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("esperado 200, recebido %d", w.Code)
	}

	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodGet, "/history", nil)
	r.ServeHTTP(w, req)

	var rolls []RollResult
	json.Unmarshal(w.Body.Bytes(), &rolls)
	if len(rolls) != 0 {
		t.Errorf("esperado histórico vazio após limpar, recebido %d itens", len(rolls))
	}
}
