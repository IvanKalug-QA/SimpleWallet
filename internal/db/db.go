package db

import (
	"simplewallet/internal/schemas"
)

type DB interface {
	AddOperation(operation schemas.AddOperation) error
	GetInfo(walletID string) (int64, error)
}
