package api

import (
	"net/http"
	"strconv"

	"github.com/arman-g7/chainescrow-nexus/internal/database"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Server struct {
	router *gin.Engine
	port   int
}

func NewServer(port int) *Server {
	router := gin.Default()
	server := &Server{router: router, port: port}
	server.setupRoutes()
	return server
}

func (s *Server) setupRoutes() {
	s.router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "chainescrow-nexus"})
	})

	s.router.GET("/metrics", gin.WrapH(promhttp.Handler()))
	s.router.GET("/api/trades", s.getTrades)
	s.router.GET("/api/trades/:id", s.getTradeByID)
	s.router.GET("/api/transfers/:address", s.getTransfersByAddress)
	s.router.GET("/api/stats", s.getStats)
}

func (s *Server) Start() error {
	return s.router.Run(":" + strconv.Itoa(s.port))
}

func (s *Server) getTrades(c *gin.Context) {
	var trades []database.Trade
	if err := database.DB.Order("created_at desc").Find(&trades).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, trades)
}

func (s *Server) getTradeByID(c *gin.Context) {
	id := c.Param("id")
	var trade database.Trade
	if err := database.DB.Where("trade_id = ?", id).First(&trade).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "trade not found"})
		return
	}
	c.JSON(http.StatusOK, trade)
}

func (s *Server) getTransfersByAddress(c *gin.Context) {
	address := c.Param("address")
	var transfers []database.TransferEvent
	if err := database.DB.Where("\"from\" = ? OR \"to\" = ?", address, address).Order("created_at desc").Find(&transfers).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, transfers)
}

func (s *Server) getStats(c *gin.Context) {
	var totalTrades int64
	var completedTrades int64
	var totalVolume float64

	database.DB.Model(&database.Trade{}).Count(&totalTrades)
	database.DB.Model(&database.Trade{}).Where("status = ?", "completed").Count(&completedTrades)
	database.DB.Model(&database.Trade{}).Select("COALESCE(SUM(pra_amount), 0)").Scan(&totalVolume)

	c.JSON(http.StatusOK, gin.H{
		"total_trades":     totalTrades,
		"completed_trades": completedTrades,
		"total_volume_pra": totalVolume,
	})
}
