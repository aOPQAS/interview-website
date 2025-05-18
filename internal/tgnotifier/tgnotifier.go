package tgnotifier

import (
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// твой собственный бот
// bot_token
// твой собственный айди

type TelegramNotifier struct {
	bot  *tgbotapi.BotAPI
	MyID int64
}

// функция для создания бота
func New(botToken string, myID int64) (*TelegramNotifier, error) {
	bot, err := tgbotapi.NewBotAPI(botToken)
	if err != nil {
		return nil, err
	}

	// возвращаем TelegramNotifier с ботом и ID пользователя
	return &TelegramNotifier{
		bot:  bot,
		MyID: myID,
	}, nil
}

// метод для отправки уведомлений
func (tg *TelegramNotifier) Notify(data string) error {
	// создаем сообщение
	msg := tgbotapi.NewMessage(tg.MyID, data)

	// отправляем сообщение
	_, err := tg.bot.Send(msg)
	return err
}
