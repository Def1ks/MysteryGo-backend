package main

import (
	"context"
	"fmt"
	"html"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

var globalBot *tgbotapi.BotAPI

func StartBot(bot *tgbotapi.BotAPI, webAppURL string) {
	globalBot = bot

	cmds := []tgbotapi.BotCommand{
		{Command: "start", Description: "Начать"},
		{Command: "help", Description: "Помощь"},
		{Command: "history", Description: "История круток"},
		{Command: "about", Description: "О сервисе"},
	}
	bot.Request(tgbotapi.NewSetMyCommands(cmds...))

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60
	updates := bot.GetUpdatesChan(u)
	log.Println("Bot started")

	for update := range updates {
		if update.CallbackQuery != nil {
			handleCallback(bot, update.CallbackQuery)
			continue
		}

		if update.Message == nil {
			continue
		}
		msg := update.Message
		chatID := msg.Chat.ID
		from := msg.From

		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		_, _ = EnsureUser(ctx, from.ID, from.UserName, from.FirstName, from.LastName)
		cancel()

		if msg.IsCommand() {
			switch msg.Command() {
			case "start":
				handleStart(bot, chatID)
			case "help":
				handleHelp(bot, chatID)
			case "history":
				handleHistory(bot, chatID, from.ID)
			case "about":
				handleAbout(bot, chatID)
			default:
				bot.Send(tgbotapi.NewMessage(chatID, "Неизвестная команда. /help"))
			}
			continue
		}

		switch strings.TrimSpace(msg.Text) {
		case "📜 История":
			handleHistory(bot, chatID, from.ID)
		case "❓ Помощь":
			handleHelp(bot, chatID)
		case "ℹ️ О сервисе":
			handleAbout(bot, chatID)
		}
	}
}

func mainKeyboard() tgbotapi.ReplyKeyboardMarkup {
	return tgbotapi.ReplyKeyboardMarkup{
		Keyboard: [][]tgbotapi.KeyboardButton{
			{
				tgbotapi.NewKeyboardButton("📜 История"),
				tgbotapi.NewKeyboardButton("❓ Помощь"),
			},
			{tgbotapi.NewKeyboardButton("ℹ️ О сервисе")},
		},
		ResizeKeyboard: true,
	}
}

func miniAppURL() string {
	botUsername := os.Getenv("BOT_USERNAME")
	appName := os.Getenv("MINIAPP_SHORT_NAME")
	if botUsername == "" || appName == "" {
		return ""
	}
	return fmt.Sprintf("https://t.me/%s/%s", botUsername, appName)
}

func feedbackAppLink(historyID int64) string {
	botUsername := os.Getenv("BOT_USERNAME")
	appName := os.Getenv("MINIAPP_SHORT_NAME")
	if botUsername == "" || appName == "" {
		return ""
	}
	return fmt.Sprintf("https://t.me/%s/%s?startapp=fb_%d", botUsername, appName, historyID)
}

func handleStart(bot *tgbotapi.BotAPI, chatID int64) {
	text := `🎲 <b>Привет!</b>

Я — MysteryGo.
Ты задаёшь рамки — я выбираю место.

Нажми кнопку ниже, чтобы начать 👇`

	m := tgbotapi.NewMessage(chatID, text)
	m.ParseMode = "HTML"

	link := miniAppURL()
	if link != "" {
		btn := tgbotapi.NewInlineKeyboardButtonURL("🎲 Открыть MysteryGo", link)
		m.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(
			tgbotapi.NewInlineKeyboardRow(btn),
		)
		bot.Send(m)
		kb := tgbotapi.NewMessage(chatID, "Или используй меню:")
		kb.ReplyMarkup = mainKeyboard()
		bot.Send(kb)
		return
	}

	m.ReplyMarkup = mainKeyboard()
	bot.Send(m)
}

func handleHelp(bot *tgbotapi.BotAPI, chatID int64) {
	text := `✨ <b>Как пользоваться</b>

1. Нажми «Открыть MysteryGo»
2. Выбери настроение и фильтры
3. Получи место (можно 2 перекрутки)
4. Через пару часов спрошу: дошёл ли ты?

Отзыв занимает 1 клик в чате.`

	m := tgbotapi.NewMessage(chatID, text)
	m.ParseMode = "HTML"
	bot.Send(m)
}

func handleAbout(bot *tgbotapi.BotAPI, chatID int64) {
	text := `🌑 <b>MysteryGo</b>

Не рекомендации — контролируемый хаос.
Ты ставишь границы, случай выбирает место.

Сейчас: Казань и Уфа.`

	m := tgbotapi.NewMessage(chatID, text)
	m.ParseMode = "HTML"
	bot.Send(m)
}

func handleHistory(bot *tgbotapi.BotAPI, chatID int64, telegramID int64) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	items, err := GetUserHistory(ctx, telegramID, 5)
	if err != nil {
		log.Println("history:", err)
		bot.Send(tgbotapi.NewMessage(chatID, "Не удалось загрузить историю."))
		return
	}
	if len(items) == 0 {
		bot.Send(tgbotapi.NewMessage(chatID, "Пока нет принятых мест."))
		return
	}

	var b strings.Builder
	b.WriteString("📜 <b>Твои места</b>\n\n")
	for i, h := range items {
		name := "—"
		if h.PlaceName != nil && *h.PlaceName != "" {
			name = html.EscapeString(*h.PlaceName)
		}
		addr := ""
		if h.PlaceAddress != nil {
			addr = strings.TrimSpace(*h.PlaceAddress)
			if addr != "" {
				addr = html.EscapeString(addr)
			}
		}
		t := h.CreatedAt.Format("02.01 15:04")
		// две строки на пункт, без эмодзи в пунктах
		b.WriteString(fmt.Sprintf("%d. <b>%s</b>\n", i+1, name))
		if addr != "" {
			b.WriteString(fmt.Sprintf("%s · %s\n\n", addr, t))
		} else {
			b.WriteString(fmt.Sprintf("%s\n\n", t))
		}
	}
	text := strings.TrimRight(b.String(), "\n")
	m := tgbotapi.NewMessage(chatID, text)
	m.ParseMode = "HTML"
	bot.Send(m)
}

func SendFeedbackRequest(telegramID, historyID int64, placeName string) error {
	if globalBot == nil {
		return fmt.Errorf("bot not ready")
	}

	safeName := html.EscapeString(placeName)
	text := fmt.Sprintf(
		"Как прошёл вечер?\nУдалось дойти до места «<b>%s</b>»?",
		safeName,
	)

	yes := tgbotapi.NewInlineKeyboardButtonData("✅ Да, сходил!", fmt.Sprintf("went_yes:%d", historyID))
	no := tgbotapi.NewInlineKeyboardButtonData("❌ Нет, не пошёл", fmt.Sprintf("went_no:%d", historyID))
	kb := tgbotapi.NewInlineKeyboardMarkup(tgbotapi.NewInlineKeyboardRow(yes, no))

	msg := tgbotapi.NewMessage(telegramID, text)
	msg.ParseMode = "HTML"
	msg.ReplyMarkup = kb
	_, err := globalBot.Send(msg)
	return err
}

func handleCallback(bot *tgbotapi.BotAPI, cq *tgbotapi.CallbackQuery) {
	data := cq.Data
	chatID := cq.Message.Chat.ID
	msgID := cq.Message.MessageID
	userID := cq.From.ID

	// всегда отвечаем на callback, иначе «часики»
	bot.Request(tgbotapi.NewCallback(cq.ID, ""))

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	parts := strings.SplitN(data, ":", 2)
	if len(parts) != 2 {
		return
	}
	action := parts[0]
	rest := parts[1]

	switch action {
	case "went_yes":
		historyID, err := strconv.ParseInt(rest, 10, 64)
		if err != nil {
			return
		}
		ok, placeName, err := HistoryBelongsTo(ctx, historyID, userID)
		if err != nil || !ok {
			editText(bot, chatID, msgID, "Не удалось подтвердить крутку.")
			return
		}

		_, _ = SaveWentOnly(ctx, historyID, userID, true, "")

		link := feedbackAppLink(historyID)
		text := fmt.Sprintf(
			"Отлично! Ты был в «<b>%s</b>».\n\nОцени место — займёт 20 секунд ⭐",
			html.EscapeString(placeName),
		)
		edit := tgbotapi.NewEditMessageText(chatID, msgID, text)
		edit.ParseMode = "HTML"
		if link != "" {
			btn := tgbotapi.NewInlineKeyboardButtonURL("⭐ Оценить место", link)
			kb := tgbotapi.NewInlineKeyboardMarkup(tgbotapi.NewInlineKeyboardRow(btn))
			edit.ReplyMarkup = &kb
		}
		bot.Send(edit)

	case "went_no":
		historyID, err := strconv.ParseInt(rest, 10, 64)
		if err != nil {
			return
		}
		ok, placeName, err := HistoryBelongsTo(ctx, historyID, userID)
		if err != nil || !ok {
			editText(bot, chatID, msgID, "Не удалось подтвердить крутку.")
			return
		}

		text := fmt.Sprintf(
			"Жаль, что не вышло дойти до «<b>%s</b>».\n\nПочему? (1 клик)",
			html.EscapeString(placeName),
		)
		rows := [][]tgbotapi.InlineKeyboardButton{
			{
				tgbotapi.NewInlineKeyboardButtonData("💸 Дороговато", fmt.Sprintf("skip:%d:expensive", historyID)),
				tgbotapi.NewInlineKeyboardButtonData("📍 Далеко", fmt.Sprintf("skip:%d:far", historyID)),
			},
			{
				tgbotapi.NewInlineKeyboardButtonData("🤷 Планы сменились", fmt.Sprintf("skip:%d:changed", historyID)),
				tgbotapi.NewInlineKeyboardButtonData("👎 Не зашло место", fmt.Sprintf("skip:%d:dislike", historyID)),
			},
		}
		kb := tgbotapi.NewInlineKeyboardMarkup(rows...)
		edit := tgbotapi.NewEditMessageText(chatID, msgID, text)
		edit.ParseMode = "HTML"
		edit.ReplyMarkup = &kb
		bot.Send(edit)

	case "skip":
		// skip:123:far
		sub := strings.SplitN(rest, ":", 2)
		if len(sub) != 2 {
			return
		}
		historyID, err := strconv.ParseInt(sub[0], 10, 64)
		if err != nil {
			return
		}
		reason := sub[1]
		allowed := map[string]string{
			"expensive": "skip_expensive",
			"far":       "skip_far",
			"changed":   "skip_changed",
			"dislike":   "skip_dislike",
		}
		tag, ok := allowed[reason]
		if !ok {
			return
		}

		okOwn, _, err := HistoryBelongsTo(ctx, historyID, userID)
		if err != nil || !okOwn {
			editText(bot, chatID, msgID, "Не удалось сохранить.")
			return
		}

		saved, err := SaveWentOnly(ctx, historyID, userID, false, tag)
		if err != nil || !saved {
			editText(bot, chatID, msgID, "Ошибка сохранения. Попробуй позже.")
			return
		}

		labels := map[string]string{
			"skip_expensive": "дорого",
			"skip_far":       "далеко",
			"skip_changed":   "планы сменились",
			"skip_dislike":   "не зашло место",
		}
		editText(bot, chatID, msgID, fmt.Sprintf(
			"Понял, спасибо 🙏\nПричина: <b>%s</b>.\n\nЭто поможет улучшить подборку.",
			html.EscapeString(labels[tag]),
		))
	}
}

func editText(bot *tgbotapi.BotAPI, chatID int64, msgID int, text string) {
	edit := tgbotapi.NewEditMessageText(chatID, msgID, text)
	edit.ParseMode = "HTML"
	bot.Send(edit)
}
