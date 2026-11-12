package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Clown-nerd/soko-reconcile/internal/ledger"
)

func TestCreateAndListTransactions(t *testing.T) {
	handler := New(ledger.NewMemoryStore()).Handler()
	body := `{"provider":"mpesa","provider_reference":"QAB123XYZ","occurred_at":"2026-11-12T09:00:00+03:00","amount_minor":125000,"currency":"KES","direction":"in"}`

	create := httptest.NewRequest(http.MethodPost, "/api/v1/transactions", strings.NewReader(body))
	create.Header.Set("Content-Type", "application/json")
	created := httptest.NewRecorder()
	handler.ServeHTTP(created, create)
	if created.Code != http.StatusCreated {
		t.Fatalf("POST status = %d, want %d; body: %s", created.Code, http.StatusCreated, created.Body)
	}

	list := httptest.NewRecorder()
	handler.ServeHTTP(list, httptest.NewRequest(http.MethodGet, "/api/v1/transactions", nil))
	if list.Code != http.StatusOK {
		t.Fatalf("GET status = %d, want %d", list.Code, http.StatusOK)
	}
	var response struct {
		Transactions []ledger.Transaction `json:"transactions"`
	}
	if err := json.Unmarshal(list.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode list response: %v", err)
	}
	if len(response.Transactions) != 1 || response.Transactions[0].ProviderReference != "QAB123XYZ" {
		t.Fatalf("unexpected list response: %+v", response)
	}
}

func TestCreateRejectsInvalidAndDuplicateTransactions(t *testing.T) {
	handler := New(ledger.NewMemoryStore()).Handler()
	valid := `{"provider":"mpesa","provider_reference":"QAB123XYZ","occurred_at":"2026-11-12T09:00:00Z","amount_minor":125000,"currency":"KES","direction":"in"}`

	for _, test := range []struct {
		name string
		body string
		want int
	}{
		{name: "invalid json", body: `{"provider":`, want: http.StatusBadRequest},
		{name: "unknown field", body: strings.TrimSuffix(valid, "}") + `,"secret":"never-log-me"}`, want: http.StatusBadRequest},
		{name: "invalid transaction", body: `{"provider":"mpesa","provider_reference":"x","occurred_at":"2026-11-12T09:00:00Z","amount_minor":0,"currency":"KES","direction":"in"}`, want: http.StatusUnprocessableEntity},
	} {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/api/v1/transactions", strings.NewReader(test.body))
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if response.Code != test.want {
				t.Fatalf("status = %d, want %d; body: %s", response.Code, test.want, response.Body)
			}
		})
	}

	for i := 0; i < 2; i++ {
		request := httptest.NewRequest(http.MethodPost, "/api/v1/transactions", strings.NewReader(valid))
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		want := http.StatusCreated
		if i == 1 {
			want = http.StatusConflict
		}
		if response.Code != want {
			t.Fatalf("POST attempt %d status = %d, want %d", i+1, response.Code, want)
		}
	}
}

func TestHealthEndpoint(t *testing.T) {
	response := httptest.NewRecorder()
	New(ledger.NewMemoryStore()).Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"status":"ok"`) {
		t.Fatalf("unexpected health response: status %d, body %s", response.Code, response.Body)
	}
}
