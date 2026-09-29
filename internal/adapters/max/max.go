package max

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/abelith/etu-bot/internal/models"
	maxbot "github.com/max-messenger/max-bot-api-client-go/v2"
	"github.com/max-messenger/max-bot-api-client-go/v2/model"
	"net/http"
	"strings"
)

const baseURL = "https://platform-api2.max.ru"

type Notifier struct {
	Api      *maxbot.Api
	Client   *http.Client
	BotToken string
}

func (n *Notifier) Notify(ctx context.Context, task models.NotificationTask) error {
	if _, err := n.forwardMessage(ctx, n.BotToken, task.UserID, task.SourceID); err != nil {
		return err
	}

	tagsCallback := fmt.Sprintf("ignore:tags:%s", strings.Join(task.Tags, ":"))
	tagsStr := strings.Join(task.Tags, ", ")

	kb := model.NewKeyboard()
	kb.AddRow().AddCallBack("Игнорировать теги", tagsCallback)
	kb.AddRow().AddCallBack("Игнорировать приоритет", fmt.Sprintf("ignore:priority:%d", task.Priority))
	kb.AddRow().AddCallBack("Игнорировать отправителя", fmt.Sprintf("ignore:user:%d", task.SenderID))

	msg := maxbot.NewMessage().
		SetUser(int64(task.UserID)).
		SetText(fmt.Sprintf("Получено уведомление\nПриоритет: %d\nСписок тегов: %s", task.Priority, tagsStr)).
		AddKeyboard(kb)
	if _, err := n.Api.Messages.Send(ctx, msg); err != nil {
		return err
	}

	return nil
}

func (n *Notifier) forwardMessage(ctx context.Context, token string, userID int, sourceID string) (model.SendMessageResult, error) {
	body := model.NewMessageBody{
		Link: &model.NewMessageLink{
			Type: model.LinkTypeForward,
			Mid:  sourceID,
		},
	}

	payload, err := json.Marshal(body)
	if err != nil {
		return model.SendMessageResult{}, fmt.Errorf("forwardMessage: failed to marshal body: %w", err)
	}

	url := fmt.Sprintf("%s/messages?user_id=%d", baseURL, userID)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return model.SendMessageResult{}, fmt.Errorf("forwardMessage: failed to build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", token)

	resp, err := n.Client.Do(req)
	if err != nil {
		return model.SendMessageResult{}, fmt.Errorf("forwardMessage: failed to do request: %w", err)
	}
	defer resp.Body.Close()

	var res model.SendMessageResult
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return model.SendMessageResult{}, fmt.Errorf("forwardMessage: failed to decode response: %w", err)
	}
	if resp.StatusCode >= 300 {
		return res, fmt.Errorf("forwardMessage: max api error: status %d", resp.StatusCode)
	}
	return res, nil
}
