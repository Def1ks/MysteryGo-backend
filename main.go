package main

import (
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	token := os.Getenv("BOT_TOKEN")
	isDebug := os.Getenv("DEBUG") == "true"
	webAppURL := os.Getenv("WEBAPP_URL")
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	if err := InitDB(); err != nil {
		log.Fatal("db: ", err)
	}
	defer CloseDB()

	if token == "" || token == "123456:ABC..." {
		if !isDebug {
			log.Fatal("BOT_TOKEN required in production mode (DEBUG=false)")
		}
		log.Println("WARN: BOT_TOKEN not set or dummy, running in HTTP API-only mode")
	} else {
		bot, err := tgbotapi.NewBotAPI(token)
		if err != nil {
			log.Fatal(err)
		}
		bot.Debug = isDebug
		log.Printf("Bot @%s", bot.Self.UserName)
		go StartBot(bot, webAppURL)
	}

	RegisterRoutes()

	StartFeedbackWorker(10*time.Minute, 3*time.Hour)

	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
		<-sig
		log.Println("shutdown")
		os.Exit(0)
	}()

	log.Printf("HTTP :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
