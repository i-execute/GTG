package botapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
)

var ErrWebhook = errors.New("gtg: bot api webhook rejected")

type UpdateHandler func(context.Context, Object) error

type WebhookOption func(*webhookConfig) error

type webhookConfig struct {
	secret  string
	maxBody int64
}

func ValidWebhookSecret(value string) bool {
	if len(value) < 1 || len(value) > 256 {
		return false
	}
	for i := range len(value) {
		c := value[i]
		if (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') && (c < '0' || c > '9') && c != '_' && c != '-' {
			return false
		}
	}
	return true
}

func WithWebhookSecret(secret string) WebhookOption {
	return func(value *webhookConfig) error {
		if !ValidWebhookSecret(secret) {
			return ErrConfig
		}
		value.secret = secret
		return nil
	}
}

func WithWebhookLimit(limit int64) WebhookOption {
	return func(value *webhookConfig) error {
		if limit < 1024 || limit > 32<<20 {
			return ErrConfig
		}
		value.maxBody = limit
		return nil
	}
}

func Webhook(handler UpdateHandler, options ...WebhookOption) (http.Handler, error) {
	if handler == nil {
		return nil, ErrConfig
	}
	value := webhookConfig{maxBody: 1 << 20}
	for _, option := range options {
		if option == nil {
			return nil, ErrConfig
		}
		if err := option(&value); err != nil {
			return nil, err
		}
	}
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost {
			writer.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		if value.secret != "" && !secureEqual(value.secret, request.Header.Get("X-Telegram-Bot-Api-Secret-Token")) {
			writer.WriteHeader(http.StatusUnauthorized)
			return
		}
		body, bp, exceeded, err := readResponseBody(request.Body, value.maxBody)
		if err != nil || exceeded {
			putRespSlice(bp)
			writer.WriteHeader(http.StatusRequestEntityTooLarge)
			return
		}
		var update Object
		err = json.Unmarshal(body, &update)
		// RawMessage owns its bytes. Release the body before user code runs.
		putRespSlice(bp)
		if err != nil || !validUpdateEnvelope(update) {
			writer.WriteHeader(http.StatusBadRequest)
			return
		}
		if err := handler(request.Context(), update); err != nil {
			writer.WriteHeader(http.StatusInternalServerError)
			return
		}
		writer.WriteHeader(http.StatusNoContent)
	}), nil
}
