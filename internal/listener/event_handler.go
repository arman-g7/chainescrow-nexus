package listener

import (
	"fmt"
	"log"
	"math/big"
	"time"

	"github.com/arman-g7/chainescrow-nexus/internal/database"
	"github.com/arman-g7/chainescrow-nexus/internal/service"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type EventHandler struct {
	tradingService      *service.TradingService
	notificationService *service.NotificationService
}

func NewEventHandler(tradingService *service.TradingService, notificationService *service.NotificationService) *EventHandler {
	return &EventHandler{tradingService: tradingService, notificationService: notificationService}
}

func (h *EventHandler) OnTradeCreated(vLog types.Log) {
	tradeID := topicUint64(vLog, 1)
	buyer := topicAddress(vLog, 2)
	seller := topicAddress(vLog, 3)
	praAmount, irrAmount := parseTradeAmounts(vLog.Data)

	trade := database.Trade{
		TradeID:   tradeID,
		Buyer:     buyer.Hex(),
		Seller:    seller.Hex(),
		PRAAmount: weiToFloat(praAmount),
		IRRAmount: weiToFloat(irrAmount),
		Status:    "pending",
		TxHash:    vLog.TxHash.Hex(),
		CreatedAt: time.Now(),
	}

	if err := database.DB.Create(&trade).Error; err != nil {
		log.Printf("failed to persist trade_created event: %v", err)
		return
	}

	h.notificationService.SaveNotification(
		"trade_created",
		"New escrow trade created",
		fmt.Sprintf("Trade %d was created by seller %s", tradeID, seller.Hex()),
		&tradeID,
		vLog.TxHash.Hex(),
	)
}

func (h *EventHandler) OnPaymentConfirmed(vLog types.Log) {
	tradeID := topicUint64(vLog, 1)
	now := time.Now()

	database.DB.Model(&database.Trade{}).Where("trade_id = ?", tradeID).Updates(map[string]interface{}{
		"status":  "paid",
		"paid_at": now,
	})

	h.notificationService.SaveNotification(
		"payment_confirmed",
		"Payment confirmed",
		fmt.Sprintf("Off-chain payment was confirmed for trade %d", tradeID),
		&tradeID,
		vLog.TxHash.Hex(),
	)

	go h.tradingService.ProcessPayout(tradeID)
}

func (h *EventHandler) OnTradeCompleted(vLog types.Log) {
	tradeID := topicUint64(vLog, 1)
	now := time.Now()

	database.DB.Model(&database.Trade{}).Where("trade_id = ?", tradeID).Updates(map[string]interface{}{
		"status":       "completed",
		"completed_at": now,
	})

	h.tradingService.OnTradeCompleted(tradeID)
	h.notificationService.SaveNotification(
		"trade_completed",
		"Trade completed",
		fmt.Sprintf("Escrow released tokens for trade %d", tradeID),
		&tradeID,
		vLog.TxHash.Hex(),
	)
}

func (h *EventHandler) OnTradeCancelled(vLog types.Log) {
	tradeID := topicUint64(vLog, 1)
	database.DB.Model(&database.Trade{}).Where("trade_id = ?", tradeID).Update("status", "cancelled")

	h.notificationService.SaveNotification(
		"trade_cancelled",
		"Trade cancelled",
		fmt.Sprintf("Trade %d was cancelled and escrowed tokens were refunded", tradeID),
		&tradeID,
		vLog.TxHash.Hex(),
	)
}

func (h *EventHandler) OnTokenTransfer(vLog types.Log, from, to common.Address, amount *big.Int) {
	transfer := database.TransferEvent{
		From:      from.Hex(),
		To:        to.Hex(),
		Amount:    weiToFloat(amount),
		TxHash:    vLog.TxHash.Hex(),
		BlockNum:  vLog.BlockNumber,
		CreatedAt: time.Now(),
	}

	if err := database.DB.Create(&transfer).Error; err != nil {
		log.Printf("failed to persist transfer event: %v", err)
		return
	}

	h.notificationService.SaveNotification(
		"transfer",
		"Token transfer detected",
		fmt.Sprintf("%.6f PRA moved from %s to %s", transfer.Amount, from.Hex(), to.Hex()),
		nil,
		vLog.TxHash.Hex(),
	)
}

func topicUint64(vLog types.Log, index int) uint64 {
	if len(vLog.Topics) <= index {
		return 0
	}
	return vLog.Topics[index].Big().Uint64()
}

func topicAddress(vLog types.Log, index int) common.Address {
	if len(vLog.Topics) <= index {
		return common.Address{}
	}
	return common.BytesToAddress(vLog.Topics[index].Bytes()[12:])
}

func parseTradeAmounts(data []byte) (*big.Int, *big.Int) {
	praAmount := big.NewInt(0)
	irrAmount := big.NewInt(0)
	if len(data) >= 32 {
		praAmount = new(big.Int).SetBytes(data[:32])
	}
	if len(data) >= 64 {
		irrAmount = new(big.Int).SetBytes(data[32:64])
	}
	return praAmount, irrAmount
}

func weiToFloat(value *big.Int) float64 {
	if value == nil {
		return 0
	}
	amount := new(big.Float).SetInt(value)
	amount.Quo(amount, big.NewFloat(1e18))
	result, _ := amount.Float64()
	return result
}
