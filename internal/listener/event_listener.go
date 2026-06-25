package listener

import (
	"context"
	"log"
	"math/big"

	"github.com/arman-g7/chainescrow-nexus/internal/config"
	"github.com/arman-g7/chainescrow-nexus/internal/service"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

type EventListener struct {
	wsClient   *ethclient.Client
	escrowAddr common.Address
	tokenAddr  common.Address
	handlers   *EventHandler
}

func NewEventListener(handlers *EventHandler) (*EventListener, error) {
	wsClient, err := ethclient.Dial(config.AppConfig.RpcWsURL)
	if err != nil {
		return nil, err
	}

	return &EventListener{
		wsClient:   wsClient,
		escrowAddr: common.HexToAddress(config.AppConfig.PraEscrowAddr),
		tokenAddr:  common.HexToAddress(config.AppConfig.PraTokenAddr),
		handlers:   handlers,
	}, nil
}

func (el *EventListener) StartListening(ctx context.Context) {
	logs := make(chan types.Log)
	query := ethereum.FilterQuery{
		Addresses: []common.Address{el.escrowAddr, el.tokenAddr},
	}

	subscription, err := el.wsClient.SubscribeFilterLogs(ctx, query, logs)
	if err != nil {
		log.Printf("event subscription failed: %v", err)
		return
	}

	log.Println("websocket connected; listening for token and escrow events")

	for {
		select {
		case err := <-subscription.Err():
			log.Printf("subscription error: %v", err)
			return
		case vLog := <-logs:
			service.TransactionsProcessed.Inc()
			el.processLog(vLog)
		case <-ctx.Done():
			log.Println("event listener stopped")
			return
		}
	}
}

func (el *EventListener) processLog(vLog types.Log) {
	if vLog.Address == el.escrowAddr {
		el.processEscrowEvent(vLog)
		return
	}
	if vLog.Address == el.tokenAddr {
		el.processTokenEvent(vLog)
	}
}

func (el *EventListener) processEscrowEvent(vLog types.Log) {
	if len(vLog.Topics) == 0 {
		return
	}

	switch vLog.Topics[0] {
	case eventID("TradeCreated(uint256,address,address,uint256,uint256)"):
		el.handlers.OnTradeCreated(vLog)
	case eventID("PaymentConfirmed(uint256,address)"):
		el.handlers.OnPaymentConfirmed(vLog)
	case eventID("TradeCompleted(uint256,address)"):
		el.handlers.OnTradeCompleted(vLog)
	case eventID("TradeCancelled(uint256)"):
		el.handlers.OnTradeCancelled(vLog)
	default:
		log.Printf("unknown escrow event: %s", vLog.Topics[0].Hex())
	}
}

func (el *EventListener) processTokenEvent(vLog types.Log) {
	if len(vLog.Topics) < 3 || vLog.Topics[0] != eventID("Transfer(address,address,uint256)") {
		return
	}

	from := indexedAddress(vLog.Topics[1])
	to := indexedAddress(vLog.Topics[2])
	amount := new(big.Int).SetBytes(vLog.Data)
	el.handlers.OnTokenTransfer(vLog, from, to, amount)
}

func eventID(signature string) common.Hash {
	return crypto.Keccak256Hash([]byte(signature))
}

func indexedAddress(topic common.Hash) common.Address {
	return common.BytesToAddress(topic.Bytes()[12:])
}
