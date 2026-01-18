package pgx

import (
	"context"
	"simplewallet/internal/schemas"

	"github.com/jackc/pgx/v5/pgxpool"
)

type DB struct {
	Pool *pgxpool.Pool
}

func (db *DB) AddOperation(operation schemas.AddOperation) error {
	query := `
        INSERT INTO wallet (wallet_id, operation_type, amount)
        VALUES ($1, $2, $3)
    `

	_, err := db.Pool.Exec(context.Background(), query,
		operation.WalletId,
		operation.OperationType,
		operation.Amount,
	)

	return err
}

func (db *DB) GetInfo(walletID string) (int64, error) {
	query := `
        SELECT COALESCE(SUM(
            CASE 
                WHEN operation_type = 'deposit' THEN amount
                WHEN operation_type = 'withdrawal' THEN -amount
                ELSE 0
            END
        ), 0) as balance
        FROM wallet
        WHERE wallet_id = $1
    `

	var balance int64
	err := db.Pool.QueryRow(context.Background(), query, walletID).Scan(&balance)
	return balance, err
}

func New(connString string) (*DB, error) {
	pool, err := pgxpool.New(context.Background(), connString)
	if err != nil {
		return nil, err
	}
	return &DB{Pool: pool}, nil
}
