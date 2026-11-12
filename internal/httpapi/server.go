package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/Clown-nerd/soko-reconcile/internal/ledger"
)

const maxRequestBytes = 1 << 20

type Server struct {
	store ledger.Store
}

func New(store ledger.Store) *Server {
	return &Server{store: store}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.health)
	mux.HandleFunc("GET /readyz", s.health)
	mux.HandleFunc("GET /api/v1/transactions", s.listTransactions)
	mux.HandleFunc("POST /api/v1/transactions", s.createTransaction)
	return mux
}

func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) listTransactions(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"transactions": s.store.List()})
}

func (s *Server) createTransaction(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBytes)
	var transaction ledger.Transaction
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&transaction); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Request body must contain one valid transaction object.")
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "invalid_json", "Request body must contain one JSON value.")
		return
	}

	created, err := s.store.Create(transaction)
	switch {
	case errors.Is(err, ledger.ErrInvalidTransaction):
		writeError(w, http.StatusUnprocessableEntity, "invalid_transaction", "Provide a provider, reference, timestamp, positive KES amount, and direction (in or out).")
	case errors.Is(err, ledger.ErrDuplicateReference):
		writeError(w, http.StatusConflict, "duplicate_reference", "A transaction with this provider and reference already exists.")
	case err != nil:
		writeError(w, http.StatusInternalServerError, "internal_error", "The transaction could not be recorded.")
	default:
		writeJSON(w, http.StatusCreated, created)
	}
}

type errorResponse struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	var response errorResponse
	response.Error.Code = code
	response.Error.Message = message
	writeJSON(w, status, response)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
