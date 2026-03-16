package main

import (
	"fmt"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/joho/godotenv"
	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/mem"
)

// Global variables for bot instance and monitoring storage
var (
	bot       *tgbotapi.BotAPI
	chatID    int64
	lastStats = make(map[string]interface{})
)

func main() {
	// Load environment variables from .env file
	godotenv.Load()

	token := os.Getenv("BOT_TOKEN")
	chatID, _ = strconv.ParseInt(os.Getenv("MY_ID"), 10, 64)
	bot, _ = tgbotapi.NewBotAPI(token)

	// Background monitoring goroutine to collect system metrics
	go func() {
		for {
			// Get CPU usage percentage over a 1-second interval
			cpuPercent, _ := cpu.Percent(time.Second, false)
			// Get virtual memory statistics
			v, _ := mem.VirtualMemory()

			// Store metrics in the global map
			lastStats["cpu"] = cpuPercent[0]
			lastStats["ram"] = v.UsedPercent

			// Wait for 5 seconds before the next check
			time.Sleep(5 * time.Second)
		}
	}()

	// Initialize Gin router with default middleware (logger and recovery)
	r := gin.Default()

	// Load HTML templates from the specified directory
	r.LoadHTMLGlob("templates/*.html")

	// Render the main dashboard page
	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", nil)
	})

	// API endpoint to get the current system status in JSON format
	r.GET("/status", func(c *gin.Context) {
		c.JSON(http.StatusOK, lastStats)
	})

	// API endpoint to manually trigger a Telegram alert with current stats
	r.POST("/send-alert", func(c *gin.Context) {
		msgText := fmt.Sprintf("📊 Manual Report: CPU %.2f%%, RAM %.2f%%",
			lastStats["cpu"], lastStats["ram"])

		msg := tgbotapi.NewMessage(chatID, msgText)
		bot.Send(msg)

		c.Status(http.StatusOK)
	})

	// Debug: Check if template files are accessible
	files, _ := os.ReadDir("./templates")
	for _, file := range files {
		fmt.Printf("Template found: %s\n", file.Name())
	}

	// Start the HTTP server on port 8080
	r.Run(":8080")
}
