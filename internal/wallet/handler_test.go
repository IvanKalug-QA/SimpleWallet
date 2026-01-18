package wallet

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"simplewallet/internal/db"
	"simplewallet/internal/schemas"
	"testing"
)

func TestAddOperation_TableTests(t *testing.T) {
	tests := []struct {
		name        string
		requestJSON string
		wantStatus  int
		wantError   bool
	}{
		{
			name: "Успешный депозит",
			requestJSON: `{
                "wallet_id": "550e8400-e29b-41d4-a716-446655440000",
                "operation_type": "deposit",
                "amount": 1000
            }`,
			wantStatus: http.StatusCreated,
			wantError:  false,
		},
		{
			name: "Успешное снятие",
			requestJSON: `{
                "wallet_id": "550e8400-e29b-41d4-a716-446655440000",
                "operation_type": "withdrawal",
                "amount": 500
            }`,
			wantStatus: http.StatusCreated,
			wantError:  false,
		},
		{
			name:        "Невалидный JSON",
			requestJSON: `{ invalid json }`,
			wantStatus:  http.StatusBadRequest,
			wantError:   true,
		},
		{
			name: "Некорректный тип операции",
			requestJSON: `{
                "wallet_id": "550e8400-e29b-41d4-a716-446655440000",
                "operation_type": "invalid",
                "amount": 1000
            }`,
			wantStatus: http.StatusBadRequest,
			wantError:  true,
		},
		{
			name: "Нулевая сумма",
			requestJSON: `{
                "wallet_id": "550e8400-e29b-41d4-a716-446655440000",
                "operation_type": "deposit",
                "amount": 0
            }`,
			wantStatus: http.StatusCreated,
			wantError:  false,
		},
		{
			name: "Отрицательная сумма",
			requestJSON: `{
                "wallet_id": "550e8400-e29b-41d4-a716-446655440000",
                "operation_type": "deposit",
                "amount": -100
            }`,
			wantStatus: http.StatusCreated,
			wantError:  false,
		},
		{
			name: "Отсутствует wallet_id",
			requestJSON: `{
                "operation_type": "deposit",
                "amount": 1000
            }`,
			wantStatus: http.StatusBadRequest,
			wantError:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockDB := &db.MockDB{}
			handler := &WalletHandler{DB: mockDB}

			req := httptest.NewRequest("POST", "/api/v1/wallet",
				bytes.NewReader([]byte(tt.requestJSON)))
			req.Header.Set("Content-Type", "application/json")

			rr := httptest.NewRecorder()
			handler.AddOperation()(rr, req)

			if rr.Code != tt.wantStatus {
				t.Errorf("получили статус %d, ожидали %d", rr.Code, tt.wantStatus)
				t.Logf("тело ответа: %s", rr.Body.String())
			}

			if tt.wantError {
				var resp map[string]interface{}
				if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
					t.Errorf("не удалось распарсить ответ: %v", err)
					return
				}
				if _, hasError := resp["error"]; !hasError {
					t.Error("ожидалась ошибка в ответе")
					t.Logf("полный ответ: %s", rr.Body.String())
				}
			} else {
				var resp map[string]interface{}
				if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
					t.Errorf("не удалось распарсить ответ: %v", err)
					return
				}

				if status, ok := resp["status"]; ok && status != "OK" {
					t.Errorf("ожидался статус 'OK', получили '%v'", status)
				}
			}
		})
	}
}

func TestGetInfo_TableTests(t *testing.T) {
	tests := []struct {
		name         string
		pathParam    string
		wantStatus   int
		wantError    bool
		wantResponse schemas.WalletInfo
	}{
		{
			name:         "Успешное получение",
			pathParam:    "550e8400-e29b-41d4-a716-446655440000",
			wantStatus:   http.StatusOK,
			wantError:    false,
			wantResponse: schemas.WalletInfo{Balance: 1500},
		},
		{
			name:       "Несуществующий кошелек",
			pathParam:  "test-123",
			wantStatus: http.StatusNotFound,
			wantError:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockDB := &db.MockDB{Operations: []schemas.AddOperation{{
				WalletId:      "550e8400-e29b-41d4-a716-446655440000",
				OperationType: "deposit",
				Amount:        1500,
			}}}
			handler := &WalletHandler{DB: mockDB}

			req := httptest.NewRequest("GET", "/api/v1/wallet/", nil)
			req.Header.Set("Content-Type", "application/json")

			rr := httptest.NewRecorder()
			req.SetPathValue("WALLET_UUID", tt.pathParam)
			handler.GetInfo()(rr, req)

			if rr.Code != tt.wantStatus {
				t.Errorf("получили статус %d, ожидали %d", rr.Code, tt.wantStatus)
				t.Logf("тело ответа: %s", rr.Body.String())
			}

			if tt.wantError {
				var resp map[string]interface{}
				if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
					t.Errorf("не удалось распарсить ответ: %v", err)
					return
				}
				if _, hasError := resp["error"]; !hasError {
					t.Error("ожидалась ошибка в ответе")
					t.Logf("полный ответ: %s", rr.Body.String())
				}
			} else {
				var Balance schemas.WalletInfo
				if err := json.Unmarshal(rr.Body.Bytes(), &Balance); err != nil {
					t.Errorf("не удалось распарсить ответ: %v", err)
					return
				}

				if Balance.Balance != tt.wantResponse.Balance {
					t.Errorf("ожидался баланс %v, получили '%v'", tt.wantResponse.Balance, Balance.Balance)
				}
			}
		})
	}
}
