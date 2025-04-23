package tgnotifier

import (
	"log"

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
func New(botToken string, myID int64) *TelegramNotifier {
	bot, err := tgbotapi.NewBotAPI(botToken)
	// проверяем смогли ли мы создать бота, если нет, то вызываем фатальную ошибку
	if err != nil {
		log.Fatal("произошла ошибка когда мы создавали бота", err)
		return nil
	}

	// возвращаем TelegramNotifier с ботом и ID пользователя
	return &TelegramNotifier{
		bot:  bot,
		MyID: myID,
	}
}

// метод для отправки уведомлений
func (tg *TelegramNotifier) Notify(data string) error {
	// создаем сообщение
	msg := tgbotapi.NewMessage(tg.MyID, data)

	// отправляем сообщение
	_, err := tg.bot.Send(msg)
	return err
}
