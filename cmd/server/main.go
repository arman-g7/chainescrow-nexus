package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/arman-g7/chainescrow-nexus/internal/api"
	"github.com/arman-g7/chainescrow-nexus/internal/config"
	"github.com/arman-g7/chainescrow-nexus/internal/database"
	"github.com/arman-g7/chainescrow-nexus/internal/listener"
	"github.com/arman-g7/chainescrow-nexus/internal/service"
)

func main() {
	config.LoadConfig()
	database.InitDB()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	tradingService := service.NewTradingService()
	notificationService := service.NewNotificationService()
	eventHandler := listener.NewEventHandler(tradingService, notificationService)

	if blockchainConfigReady() {
		eventListener, err := listener.NewEventListener(eventHandler)
		if err != nil {
			log.Printf("blockchain listener disabled: %v", err)
		} else {
			go eventListener.StartListening(ctx)
		}
	} else {
		log.Println("blockchain listener disabled: missing RPC or contract address configuration")
	}

	apiServer := api.NewServer(config.AppConfig.APIPort)
	go func() {
		if err := apiServer.Start(); err != nil {
			log.Printf("api server stopped: %v", err)
		}
	}()

	log.Println("ChainEscrow Nexus backend started")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down gracefully")
	cancel()
	time.Sleep(2 * time.Second)
}

func blockchainConfigReady() bool {
	cfg := config.AppConfig
	return cfg.RpcWsURL != "" && cfg.PraTokenAddr != "" && cfg.PraEscrowAddr != ""
}
