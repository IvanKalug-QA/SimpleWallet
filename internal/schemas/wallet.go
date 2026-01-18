package schemas

type AddOperation struct {
	WalletId      string `json:"wallet_id"`
	OperationType string `json:"operation_type"`
	Amount        int64  `json:"amount"`
}

type WalletInfo struct {
	Balance int64 `json:"balance"`
}

var OperationType = map[string]struct{}{
	"deposit":    {},
	"withdrawal": {},
}
