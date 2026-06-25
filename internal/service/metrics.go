package service

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	LatestBlock = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "chainescrow_latest_block",
		Help: "Latest observed block height.",
	})

	TransactionsProcessed = promauto.NewCounter(prometheus.CounterOpts{
		Name: "chainescrow_transactions_processed_total",
		Help: "Total number of processed blockchain events.",
	})

	ContractCalls = promauto.NewCounter(prometheus.CounterOpts{
		Name: "chainescrow_contract_calls_total",
		Help: "Total number of contract-related events handled by the backend.",
	})

	ContractReverts = promauto.NewCounter(prometheus.CounterOpts{
		Name: "chainescrow_contract_reverts_total",
		Help: "Total number of contract reverts detected by the backend.",
	})
)
