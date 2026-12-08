package controller

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"interview/exchange-rate-cache/internal/service"
)

type rateGetter interface {
	GetExchangeRate(context.Context, service.Pair) (float64, error)
}

// The HTTP adapter is supplied infrastructure; no changes are required here.
type API struct {
	service rateGetter
}

func NewHandler(service rateGetter) http.Handler {
	api := &API{service: service}
	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok\n"))
	})
	mux.HandleFunc("/rate", api.handleRate)

	return mux
}

func (a *API) handleRate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		writeJSON(w, 405, map[string]string{"error": "method not allowed"})
		return
	}

	p, err := service.ParsePair(r.URL.Query().Get("from"), r.URL.Query().Get("to"))
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}

	rate, err := a.service.GetExchangeRate(r.Context(), p)
	if err != nil {
		status := http.StatusInternalServerError

		switch {
		case errors.Is(err, service.ErrNotImplemented):
			status = http.StatusNotImplemented
		case errors.Is(err, service.ErrInvalidPair):
			status = http.StatusBadRequest
		case errors.Is(err, service.ErrUnsupportedPair):
			status = http.StatusUnprocessableEntity
		case errors.Is(err, service.ErrProvider):
			status = http.StatusBadGateway
		case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
			status = http.StatusRequestTimeout
		}

		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, 200, struct {
		From string  `json:"from"`
		To   string  `json:"to"`
		Rate float64 `json:"rate"`
	}{p.From, p.To, rate})
}

func writeJSON(w http.ResponseWriter, status int, value interface{}) {
	data, err := json.Marshal(value)
	if err != nil {
		status = 500
		data = []byte(`{"error":"internal server error"}`)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(append(data, '\n'))
}
