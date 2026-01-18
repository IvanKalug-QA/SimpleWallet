package db

import (
	"errors"
	"fmt"
	"simplewallet/internal/schemas"
)

type MockDB struct {
	AddOperationFunc func(operation schemas.AddOperation) error
	GetInfoFunc      func(walletID string) (int64, error)
	Operations       []schemas.AddOperation
}

func (m *MockDB) AddOperation(operation schemas.AddOperation) error {
	if m.AddOperationFunc != nil {
		return m.AddOperationFunc(operation)
	}
	if operation.WalletId == "" {
		return fmt.Errorf("Skip WalletID")
	}
	m.Operations = append(m.Operations, operation)
	return nil
}

func (m *MockDB) GetInfo(walletID string) (int64, error) {
	if m.GetInfoFunc != nil {
		return m.GetInfoFunc(walletID)
	}

	var balance int64
	for _, op := range m.Operations {
		if op.WalletId == walletID {
			switch op.OperationType {
			case "deposit":
				balance += op.Amount
			case "withdrawal":
				balance -= op.Amount
			}
		}
	}

	if balance == 0 && len(m.Operations) > 0 {
		return 0, errors.New("wallet not found")
	}

	return balance, nil
}
