package botutil

import (
	"admin/config"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

var (
	// CsSkinTGBot csSkin告警群
	CsSkinTGBot = newTGNotify(config.Cache.TGBotKey, "-4902080939")
)

type TGNotify struct {
	BotToken string
	ChatId   string
}

func newTGNotify(botToken string, chatId string) *TGNotify {
	return &TGNotify{
		BotToken: botToken,
		ChatId:   chatId,
	}
}

func (t *TGNotify) SendMessage(msg string) error {
	apiUrl := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", t.BotToken)
	body := map[string]string{
		"chat_id": t.ChatId,
		"text":    msg,
	}
	jsonBody, _ := json.Marshal(body)

	res, err := http.Post(apiUrl, "application/json", bytes.NewBuffer(jsonBody))
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("telegram response status code %d, msg: %s", res.StatusCode, msg)
	}

	return nil
}
