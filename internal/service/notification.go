package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/arman-g7/chainescrow-nexus/internal/config"
	"github.com/arman-g7/chainescrow-nexus/internal/database"
)

type NotificationService struct{}

func NewNotificationService() *NotificationService {
	return &NotificationService{}
}

func (ns *NotificationService) SendTelegramMessage(message string) error {
	if config.AppConfig.TelegramBotToken == "" || config.AppConfig.TelegramChatID == "" {
		log.Println("telegram is not configured; notification skipped")
		return nil
	}

	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", config.AppConfig.TelegramBotToken)
	payload := map[string]string{
		"chat_id":    config.AppConfig.TelegramChatID,
		"text":       message,
		"parse_mode": "HTML",
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return fmt.Errorf("telegram returned status %s", resp.Status)
	}

	log.Printf("telegram notification sent")
	return nil
}

func (ns *NotificationService) SaveNotification(notifType, title, message string, tradeID *uint64, txHash string) {
	notification := database.Notification{
		Type:    notifType,
		Title:   title,
		Message: message,
		TradeID: tradeID,
		TxHash:  txHash,
		SentAt:  time.Now(),
	}

	if err := database.DB.Create(&notification).Error; err != nil {
		log.Printf("failed to save notification: %v", err)
	}

	go func() {
		if err := ns.SendTelegramMessage(fmt.Sprintf("<b>%s</b>\n%s", title, message)); err != nil {
			log.Printf("failed to send telegram notification: %v", err)
		}
	}()
}
