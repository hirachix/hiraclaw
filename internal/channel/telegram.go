package channel

import (
    "log"

    tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type TelegramChannel struct {
    bot     *tgbotapi.BotAPI
    handler MessageHandler
    updates tgbotapi.UpdatesChannel
    running bool
}

func NewTelegramChannel(token string, handler MessageHandler) (*TelegramChannel, error) {
    bot, err := tgbotapi.NewBotAPI(token)
    if err != nil {
        return nil, err
    }
    
    bot.Debug = false
    log.Printf("✅ Telegram bot authorized: @%s", bot.Self.UserName)
    
    u := tgbotapi.NewUpdate(0)
    u.Timeout = 60
    
    updates := bot.GetUpdatesChan(u)
    
    return &TelegramChannel{
        bot:     bot,
        handler: handler,
        updates: updates,
        running: true,
    }, nil
}

func (t *TelegramChannel) Start() {
    for t.running {
        select {
        case update := <-t.updates:
            if update.Message != nil && update.Message.Text != "" {
                response := t.handler.ProcessMessage(update.Message.Text, update.Message.From.UserName)
                msg := tgbotapi.NewMessage(update.Message.Chat.ID, response)
                t.bot.Send(msg)
            }
        }
    }
}

func (t *TelegramChannel) Stop() {
    t.running = false
    t.bot.StopReceivingUpdates()
}