package database

import "time"

type Trade struct {
	ID          uint       `json:"id" gorm:"primaryKey"`
	TradeID     uint64     `json:"trade_id" gorm:"uniqueIndex"`
	Buyer       string     `json:"buyer" gorm:"index"`
	Seller      string     `json:"seller" gorm:"index"`
	PRAAmount   float64    `json:"pra_amount"`
	IRRAmount   float64    `json:"irr_amount"`
	Status      string     `json:"status" gorm:"index"`
	TxHash      string     `json:"tx_hash" gorm:"index"`
	CreatedAt   time.Time  `json:"created_at"`
	PaidAt      *time.Time `json:"paid_at,omitempty"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

type TransferEvent struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	From      string    `json:"from" gorm:"index"`
	To        string    `json:"to" gorm:"index"`
	Amount    float64   `json:"amount"`
	TxHash    string    `json:"tx_hash" gorm:"uniqueIndex"`
	BlockNum  uint64    `json:"block_number"`
	CreatedAt time.Time `json:"created_at"`
}

type Notification struct {
	ID      uint      `json:"id" gorm:"primaryKey"`
	Type    string    `json:"type" gorm:"index"`
	Title   string    `json:"title"`
	Message string    `json:"message"`
	TradeID *uint64   `json:"trade_id,omitempty"`
	TxHash  string    `json:"tx_hash"`
	SentAt  time.Time `json:"sent_at"`
}
