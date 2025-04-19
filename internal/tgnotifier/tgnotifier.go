package tgnotifier

import tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

// твой собственный бот
// bot_token

// твой собственный айди

type TelegramNotifier struct {
	bot  *tgbotapi.BotAPI
	MyID int64
}

func New(botToken string, myID int64) *TelegramNotifier {
	panic("не реализовано")
}

func (tg *TelegramNotifier) Notify(data string) error {
	// создается сообщение
	// сообщение отправляется
	panic("не реализовано")
}
