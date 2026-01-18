package wallet

import (
	"encoding/json"
	"net/http"
	"simplewallet/internal/db"
	"simplewallet/internal/schemas"
	"strings"
)

type WalletHandler struct {
	DB db.DB
}

func (wh *WalletHandler) AddOperation() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var operation schemas.AddOperation
		if err := json.NewDecoder(r.Body).Decode(&operation); err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"error": "Error from decoding"}`))
			return
		}
		defer r.Body.Close()
		if _, ok := schemas.OperationType[strings.ToLower(operation.OperationType)]; !ok {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"error": "Invalid opration type"}`))
			return
		}
		operation.OperationType = strings.ToLower(operation.OperationType)
		if err := wh.DB.AddOperation(operation); err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"error": "Invalid value in body"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"status": "OK"}`))
	}
}

func (wh *WalletHandler) GetInfo() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		WalletUUID := r.PathValue("WALLET_UUID")
		SumWallet, err := wh.DB.GetInfo(WalletUUID)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(`{"error": "Not Found"}`))
			return
		}
		var Balance schemas.WalletInfo = schemas.WalletInfo{Balance: SumWallet}
		encoder := json.NewEncoder(w)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(Balance); err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"error": "Error from encoding"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
	}
}

func NewWalletHandler(router *http.ServeMux, db db.DB) {
	handler := &WalletHandler{DB: db}
	router.HandleFunc("POST /api/v1/wallet", handler.AddOperation())
	router.HandleFunc("GET /api/v1/wallet/{WALLET_UUID}", handler.GetInfo())
}
