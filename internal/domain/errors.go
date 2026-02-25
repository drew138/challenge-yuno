package domain

import "errors"

var (
	ErrTransactionNotFound  = errors.New("transaction not found")
	ErrSettlementNotFound   = errors.New("settlement not found")
	ErrScheduleNotFound     = errors.New("schedule not found")
	ErrDuplicateTransaction = errors.New("duplicate transaction")
	ErrDuplicateSettlement  = errors.New("duplicate settlement")
	ErrInvalidScheduleType  = errors.New("invalid schedule type")
)
