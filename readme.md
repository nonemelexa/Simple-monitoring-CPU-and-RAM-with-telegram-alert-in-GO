System Monitor Bot with Dashboard
A Go-based monitoring tool that tracks CPU and RAM usage, displays metrics on a web dashboard (Gin), and sends manual alerts via Telegram.

🚀 Features
Real-time Metrics: Periodic collection of CPU and RAM usage data.

Web Dashboard: Simple HTML interface served by Gin to visualize system status.

Telegram Integration: Manual alert triggering to your personal Telegram account.

Lightweight & Concurrent: Uses Go routines for background monitoring.

🛠 Tech Stack

Language: Go

Web Framework: Gin (I chose it because it is productive, fast and concise.)

Bot API: go-telegram-bot-api (perfect for this project)

Monitoring: gopsutil (retrieving data through understandable go structures)

Configuration: godotenv

📋 Getting Started

Prerequisites
Create a Telegram bot via BotFather.

Get your BOT_TOKEN and your Telegram User ID (you can use userinfobot).

2. Configuration
Create a .env file in the root directory and add your credentials:
BOT_TOKEN=your_telegram_bot_token_here
MY_ID=your_telegram_user_id_here

3. Running the Project

go mod init "folder with main.go"
go mod tidy
go run main.go